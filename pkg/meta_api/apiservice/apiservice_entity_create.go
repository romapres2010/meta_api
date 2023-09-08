package apiservice

import (
    "context"
    "fmt"
    "reflect"
    "strings"
    "time"

    _ctx "github.com/romapres2010/meta_api/pkg/common/ctx"
    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
    _metrics "github.com/romapres2010/meta_api/pkg/common/metrics"
    _recover "github.com/romapres2010/meta_api/pkg/common/recover"
)

// CreateMarshal создать строку во внешнем сервисе
func (s *Service) CreateMarshal(ctx context.Context, entityName string, inBuf []byte, inFormat string, queryOptions _meta.QueryOptions) (outBuf []byte, outFormat string, err error) {
    requestID := _ctx.FromContextHTTPRequestID(ctx) // RequestID передается через context

    if s != nil && s.storageMap != nil && entityName != "" {

        var localCtx = s.WithOptionsCache(ctx) // Создадим новый контекст и встроим в него OptionsCache
        var entity *_meta.Entity
        var options *_meta.Options
        var inObject *_meta.Object
        var outObject *_meta.Object

        tic := time.Now()

        _log.Debug("START: requestID, entityName", requestID, entityName)

        // Meta может меняться в online - повесим запрет на чтение
        s.metaRLock()
        defer s.metaRUnLock()

        if entity = s.getEntityUnsafe(entityName); entity == nil {
            return nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity with name '%s' does not exists", entityName)).PrintfError()
        }

        if options, err = s.parseQueryOptions(localCtx, requestID, entity.Name, entity, nil, queryOptions, nil); err != nil {
            return nil, inFormat, err
        }

        // Разрешено ли вставлять
        if entity.Modify.CreateRestrict {
            return nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to create", entity.Name)).PrintfError()
        }

        { // для ссылочных полей добавим ограничение - считывать только ключи
            if len(options.Fields) > 0 {
                var refKeyFields []string
                // Добавить только поля ключей
                for _, field := range options.Fields {
                    if ref := field.Reference(); ref != nil {
                        if ref.ToKey() != nil {
                            // Для каждого поля-ссылки добавить ссылочную сущность и поля этой сущности
                            for _, toKeyField := range ref.ToKey().Fields() {
                                refKeyFields = append(refKeyFields, ref.GetTagName(options.Global.NameFormat, true)+"."+toKeyField.GetTagName(options.Global.NameFormat, true))
                            }
                        }
                    }
                }
                if len(refKeyFields) > 0 {
                    refFieldsName := options.QueryOptionsDown[s.cfg.QueryOption.FieldsFull]
                    options.QueryOptionsDown[s.cfg.QueryOption.FieldsFull] = refFieldsName + strings.Join(refKeyFields, ",")
                }
            }
        } // для ссылочных полей добавим ограничение - считывать только ключи

        if options.Global.MultiRow {
            // Распарсить многострочный запрос - список полей для JSON вернется только те, что в запросе
            if inObject, err = s.unmarshalMulti(requestID, entity, options, inBuf, inFormat, options.Global.IgnoreExtraField); err != nil {
                return nil, inFormat, err
            }

            // TODO - при массовом создании не кешировать результат
            // создать строки во внешнем сервисе - поддерживается встраивание ошибок в исходный запрос
            if outObject, err = s.createMultiUnsafe(localCtx, requestID, inObject, options.CascadeUp, options.CascadeDown, options.Global.UseCache); err != nil {
                if outObject == nil { // структуры с встроенной ошибкой нет - возвращаем просто ошибки
                    return nil, inFormat, err
                }
            }
        } else {
            // Распарсить однострочный запрос - список полей полный для сущности
            if inObject, err = s.unmarshalSingle(requestID, entity, options, inBuf, inFormat, options.Global.IgnoreExtraField); err != nil {
                return nil, inFormat, err
            }

            // создать строку во внешнем сервисе
            if outObject, err = s.createSingleUnsafe(localCtx, requestID, inObject, options.CascadeUp, options.CascadeDown, options.Global.UseCache); err != nil {
                if outObject == nil { // структуры с встроенной ошибкой нет - возвращаем просто ошибки
                    return nil, inFormat, err
                }
            }
        }

        // сформируем ответ, возможно с уже встроенной ошибкой
        if outObject != nil {
            var errInner error
            outBuf, errInner = s.marshal(requestID, outObject.Value, "Create", entityName, options.Global.OutFormat)
            if errInner != nil {
                _log.Debug("ERROR - marshal: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
                return nil, inFormat, errInner
            } else {
                _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
                return outBuf, options.Global.OutFormat, err
            }
        } else {
            _log.Debug("ERROR: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
            return nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - empty outObject", entityName))
        }
    }
    return nil, inFormat, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entityName != '' {}", []interface{}{s, entityName}).PrintfError()
}

// createMultiUnsafe создать строки во внешнем сервисе
func (s *Service) createMultiUnsafe(ctx context.Context, requestID uint64, rowsIn *_meta.Object, cascadeUp int, cascadeDown int, useCache bool) (rowsOut *_meta.Object, err error) {
    if s != nil && rowsIn != nil {

        tic := time.Now()
        errors := _err.Errors{}
        entity := rowsIn.Entity

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        // Функция восстановления после паники в reflect
        defer func() {
            if r := recover(); r != nil {
                rowsOut = nil
                err = _recover.GetRecoverError(r, requestID, "createMultiUnsafe", entity.Name)
            }
        }()

        // Обрабатываем только slice
        if !rowsIn.IsSlice {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if !rowIn.IsSlice {}", []interface{}{s, rowsIn}).PrintfError()
        }

        // Разрешено ли запрашивать
        if entity.Modify.CreateRestrict {
            return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to create", entity.Name))
        }

        // Собственно slice, из которого будем считывать данные
        rowsInValue := reflect.Indirect(rowsIn.RV)
        rowsInValueLen := rowsInValue.Len()

        // Временный объект, в который будем копировать элементы slice для дальнейшей обработки
        rowInTmp, err := s.newRowRestrict(requestID, entity, rowsIn.Options)
        if err != nil {
            return nil, err
        }

        // Сформировать выходную структуру - указатель на slice
        if rowsOut, err = s.newSliceRestrict(requestID, entity, rowsIn.Options, 0, rowsInValueLen); err != nil {
            return nil, err
        }

        // Собственно slice, в который будем вставлять
        rowsOutRV := reflect.Indirect(rowsOut.RV)

        // TODO - создавать в рамках одной транзакции ???
        { // Обработаем все строки во входной структуре
            for i := 0; i < rowsInValueLen; i++ {
                rowInPtrValue := rowsInValue.Index(i) // указатель на текущую структуру
                rowInTmp.SetFromRV(rowInPtrValue)     // Инициируем временный объект

                // создать строку во внешнем сервисе
                if rowOut, err := s.createSingleUnsafe(ctx, requestID, rowInTmp, cascadeUp, cascadeDown, false); err != nil {
                    // Если ошибки встраиваем, то добавить структуру ответа в общий список
                    if rowsIn.Options.Global.EmbedError && rowOut != nil {
                        rowsOutRV.Set(reflect.Append(rowsOutRV, rowOut.RV)) // добавляем в slice структуру из указателя - ошибки встроены
                    } else {
                        errors.Append(requestID, err) // Ошибки не встраиваем - накапливаем
                    }
                } else {
                    rowsOutRV.Set(reflect.Append(rowsOutRV, rowOut.RV)) // Успешная обработка - добавляем в slice структуру из указателя
                }
            }
        } // Обработаем все строки во входной структуре

        _metrics.IncMetaCountVec("CreateMulti", entity.Name)
        _metrics.AddMetaDurationVec("CreateMulti", entity.Name, time.Now().Sub(tic))
        _metrics.AddMetaDuration(time.Now().Sub(tic))

        if len(errors) > 0 {
            _log.Debug("ERROR: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
            return nil, errors.Error(requestID, fmt.Sprintf("Create Multi Entity '%s' - ERROR", entity.Name))
        } else {
            _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
            return rowsOut, nil
        }
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowsIn != nil {}", []interface{}{s, rowsIn}).PrintfError()
}

// createSingleUnsafe создать строку во внешнем сервисе
func (s *Service) createSingleUnsafe(ctx context.Context, requestID uint64, rowIn *_meta.Object, cascadeUp int, cascadeDown int, useCache bool) (rowOut *_meta.Object, err error) {
    if s != nil && rowIn != nil {

        tic := time.Now()
        errors := _err.Errors{} // Все ошибки накапливаем общем массиве
        entity := rowIn.Entity

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        // Обрабатываем только структуры
        if rowIn.IsSlice {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowIn.IsSlice {}", []interface{}{s, rowIn}).PrintfError()
        }

        // Разрешено ли создавать
        if entity.Modify.CreateRestrict {
            return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to create", entity.Name))
        }

        // Предобработка Marshal - каскадная обработка, вычисления - валидацию не делать
        if err = s.processMarshal(ctx, requestID, rowIn, _meta.EXPR_ACTION_PRE_MARSHAL, cascadeUp, cascadeDown, false, true, false); err != nil {
            errors.Append(requestID, err)
        }

        // Постобработка Marshal - каскадная обработка, вычисления, валидация, фильтрация
        if err = s.processPost(ctx, requestID, rowIn, _meta.EXPR_ACTION_POST_MARSHAL, true, true, false, true, false); err != nil {
            errors.Append(requestID, err)
        }

        // Если требуется сохранение
        if rowIn.Options.Global.Persist {
            // Поместить данные в cache или внешнего источника
            // TODO - Если все ошибки встроены - как понять, что была ошибка в processPost?
            if len(errors) == 0 {
                if rowOut, err = s.persistCreateSingleUnsafe(ctx, requestID, rowIn, cascadeUp, cascadeDown, useCache); err != nil {
                    errors.Append(requestID, err)
                }
            }
        } else {
            // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
            if err = rowIn.SetXmlNameValueFromTag(); err != nil {
                errors.Append(requestID, err)
            }
            rowOut = rowIn // Сохранение не требуется - транслируем назад подготовленные и валидированные данные
        }

        { // ситуация крайне странная - для контроля на время разработки
            if len(errors) == 0 && rowOut == nil {
                return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut != nil {}", []interface{}{rowOut}).PrintfError()
            }
        } // ситуация крайне странная - для контроля на время разработки

        _metrics.IncMetaCountVec("CreateSingle", entity.Name)
        _metrics.AddMetaDurationVec("CreateSingle", entity.Name, time.Now().Sub(tic))
        _metrics.AddMetaDuration(time.Now().Sub(tic))

        if len(errors) > 0 {
            return s.processErrors(requestID, rowIn, errors, rowIn.Options.Global.EmbedError, "Create Single")
        } else {
            return rowOut, nil
        }
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowIn != nil {}", []interface{}{s, rowIn}).PrintfError()
}

// persistCreateSingleUnsafe сохранить строку во внешнем сервисе
func (s *Service) persistCreateSingleUnsafe(ctx context.Context, requestID uint64, rowIn *_meta.Object, cascadeUp int, cascadeDown int, useCache bool) (rowOut *_meta.Object, err error) {
    if s != nil && rowIn != nil {

        errors := _err.Errors{} // Все ошибки накапливаем общем массиве
        entity := rowIn.Entity

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        // Обрабатываем только структуры
        if rowIn.IsSlice {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowIn.IsSlice {}", []interface{}{s, rowIn}).PrintfError()
        }

        // Разрешено ли создавать
        if entity.Modify.CreateRestrict {
            return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to create", entity.Name))
        }

        { // Поместить данные в cache или внешнего источника
            var rowResult *_meta.Object

            if useCache {
                // При использовании кэша будут созданы и возвращены все поля
                if rowResult, err = s.createCacheSingle(ctx, requestID, rowIn); err != nil {
                    errors.Append(requestID, err)
                } else {
                    if rowResult != nil {
                        if rowIn.Options.Fields != nil {
                            // Сформировать выходную структуру с нужным составом полей
                            if rowOut, err = s.newRowRestrict(requestID, entity, rowIn.Options); err != nil {
                                errors.Append(requestID, err)
                            } else {
                                // Скопируем только те поля, которые нужные в ответе
                                if err = entity.CopyObjectStruct(rowResult, rowOut, rowIn.Options.Fields); err != nil {
                                    errors.Append(requestID, err)
                                }
                            }
                        } else {
                            rowOut = rowResult // копировать структуры не нужно
                        }
                    }
                }
            } else {
                // При прямом создании возвращаются только запрошенные поля копировать не нужно
                if rowResult, err = s.createExternalSingle(ctx, requestID, rowIn); err != nil {
                    errors.Append(requestID, err)
                    //rowOut = rowIn
                } else {
                    rowOut = rowResult // копировать структуры не нужно, так как возвращаются только нужные поля
                }
            }
        } // Поместить данные в cache или внешнего источника

        { // ситуация крайне странная - для контроля на время разработки
            if len(errors) == 0 && rowOut == nil {
                return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut != nil {}", []interface{}{rowOut}).PrintfError()
            }
        } // ситуация крайне странная - для контроля на время разработки

        // Каскадная обработка для создания подчиненных объектов - родительские объекты не обрабатывать
        if len(errors) == 0 {
            if err = s.processCreate(ctx, requestID, rowIn, rowOut, cascadeUp, cascadeDown); err != nil {
                errors.Append(requestID, err)
            }
        }

        // Пост обработка только для полей, которые нужно возвращать
        if len(errors) == 0 {
            if err = s.processGet(ctx, requestID, rowIn, rowOut, _meta.EXPR_ACTION_POST_GET, cascadeUp, cascadeDown, rowOut.Options.Global.Validate, true); err != nil {
                errors.Append(requestID, err)
            }
        }

        if len(errors) > 0 {
            return s.processErrors(requestID, rowIn, errors, rowIn.Options.Global.EmbedError, "Persist Single")
        } else {
            return rowOut, nil
        }
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowIn != nil {}", []interface{}{s, rowIn}).PrintfError()
}

// createCacheSingle создать строку во внешнем сервисе
func (s *Service) createCacheSingle(ctx context.Context, requestID uint64, rowIn *_meta.Object) (rowOut *_meta.Object, err error) {
    if s != nil && rowIn != nil {

        tic := time.Now()
        entity := rowIn.Entity

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        // Создадим во внешнем сервисе и вернем ВСЕ поля
        if rowOut, err = s.createExternalSingle(ctx, requestID, rowIn); err != nil {
            return nil, err
        }

        // Добавим считанные данные в cache
        if rowOut != nil {
            // В кэш сохраняем все поля из внешнего сервиса со всеми ключами
            if err = s.cacheSetRowUnsafe(nil, rowOut); err != nil {
                return nil, err
            }
        }

        _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

        return rowOut, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowIn != nil {}", []interface{}{s, rowIn}).PrintfError()
}

// createExternalSingle создать строку во внешнем сервисе
func (s *Service) createExternalSingle(ctx context.Context, requestID uint64, rowIn *_meta.Object) (rowOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && rowIn != nil {

        tic := time.Now()
        entity := rowIn.Entity

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        if entity.StorageName == "" {
            return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - empty 'storage_name'", entity.Name))
        }

        strg, err := s.getStorage(entity.StorageName)
        if err != nil {
            return nil, err
        }

        if rowOut, err = s.newRowRestrict(requestID, entity, rowIn.Options); err != nil {
            return nil, err
        }

        // создать строку и получить назад указанные поля из БД
        if err = strg.Create(ctx, requestID, rowIn.Options.Global.TxExternal, rowIn, rowOut); err != nil {
            return nil, err
        }

        // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
        if err = rowOut.SetXmlNameValueFromTag(); err != nil {
            return nil, err
        }

        //
        //// Сформировать структуру - для возврата из БД ключевых полей, если сущность без ключа, то вернутся все поля
        //var rowOutPKPtr interface{}
        //outKeyFields := entity.PKFieldsMap() // Только поля первичного ключа
        //rowOutPKPtr, _, err = s.newRowPtrRestrict(requestID, entity, outKeyFields)
        //if err != nil {
        //	return nil, err
        //}
        //
        //// создать строку и получить назад только ключевые поля из БД
        //if err = s.storage.Create(ctx, requestID, txExternalId, entity, inFields, rowInPtr, outKeyFields, rowOutPKPtr); err != nil {
        //	return nil, err
        //}
        //
        //// Считать из внешнего сервиса после создания по PK, если PK не существует, то выше уже вернули полностью строку
        //if entity.pkKey != nil {
        //	var queryOptions = make(storage.QueryOptionsParse)
        //	var pkArgs []interface{}
        //	var exists bool
        //
        //	// Подготовим список значений PK
        //	if pkArgs, err = entity.KeyFieldsValuePtr(entity.pkKey, reflect.ValueOf(rowOutPKPtr)); err != nil {
        //		return nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', PK Key '%s' - error get fields value", entity.Name, entity.pkKey.Name))
        //	}
        //
        //	// Запросим данные по PK
        //	if exists, rowOutPtr, err = s.getExternal(ctx, requestID, txExternalId, entity, outFields, queryOptions, entity.pkKey, pkArgs...); err != nil {
        //		return nil, err
        //	}
        //
        //	// ситуация крайне странная
        //	if !exists {
        //		return nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', PK Key '%s' - error get new created row by PK['%s']", entity.Name, entity.pkKey.Name, _meta.ArgsToString(pkArgs)))
        //	}
        //} else {
        //	rowOutPtr = rowOutPKPtr // если PK не существует, то выше уже вернули полностью строку
        //
        //	// Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
        //	if err = entity.SetXmlNameValuePtrFromTag(reflect.ValueOf(rowOutPtr)); err != nil {
        //		return nil, err
        //	}
        //}

        _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

        return rowOut, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && rowIn != nil {}", []interface{}{s, rowIn}).PrintfError()
}
