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
	_mes "github.com/romapres2010/meta_api/pkg/common/message"
	_meta "github.com/romapres2010/meta_api/pkg/common/meta"
	_recover "github.com/romapres2010/meta_api/pkg/common/recover"

	storage "github.com/romapres2010/meta_api/pkg/meta_api/storageservice"
)

// CreateMarshal создать строку во внешнем сервисе
func (s *Service) CreateMarshal(ctx context.Context, entityName string, inBuf []byte, inFormat string, inQueryOptions storage.QueryOptions) (outBuf []byte, outFormat string, err error) {
    requestID := _ctx.FromContextHTTPRequestID(ctx) // RequestID передается через context

    if s != nil && s.storageMap != nil && entityName != "" {

        var options *Options
        var inFields _meta.FieldsMap
        var inObject *_meta.Object
        var outObject *_meta.Object
        var txExternalId uint64 // TODO заменить на входные параметры
        var queryOptions = inQueryOptions.Copy()
        keepRLock := false

        tic := time.Now()

        _log.Debug("START: requestID, entityName", requestID, entityName)

        // Meta может меняться в online - повесим запрет на чтение
        s.metaRLock()
        defer s.metaRUnLock()

        if options, err = s.parseQueryOptions(ctx, requestID, entityName, inFormat, queryOptions); err != nil {
            return nil, inFormat, err
        }

        // Разрешено ли вставлять
        if options.Entity.Modify.CreateRestrict {
            return nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to create", options.Entity.Name)).PrintfError()
        }

        if options.MultiRow {
            // Распарсить многострочный запрос - список полей для JSON вернется только те, что в запросе
            if inObject, err = s.unmarshalMulti(requestID, options.Entity, inBuf, inFormat, options.IgnoreExtraField); err != nil {
                return nil, inFormat, err
            }
        } else {
            // Распарсить однострочный запрос - список полей полный для сущности
            if inObject, err = s.unmarshalSingle(requestID, options.Entity, inBuf, inFormat, options.IgnoreExtraField); err != nil {
                return nil, inFormat, err
            }
        }

        { // для ссылочных полей добавим ограничение - считывать только ключи
            var refKeyFields []string
            refFieldsName := queryOptions[s.cfg.QueryOption.Fields]
            // Добавить только поля ключей
            for _, field := range inFields {
                if ref := field.Reference(); ref != nil {
                    if ref.ToKey() != nil {
                        // Для каждого поля-ссылки добавить ссылочную сущность и поля этой сущности
                        for _, toKeyField := range ref.ToKey().Fields() {
                            refKeyFields = append(refKeyFields, ref.GetTagName(options.NameFormat, true)+"."+toKeyField.GetTagName(options.NameFormat, true))
                        }
                    }
                }
            }
            queryOptions[s.cfg.QueryOption.Fields] = refFieldsName + strings.Join(refKeyFields, ",")
        } // для ссылочных полей добавим ограничение - считывать только ключи

        if options.MultiRow {
            // создать строки во внешнем сервисе - поддерживается встраивание ошибок в исходный запрос
            if outObject, err = s.createMultiUnsafe(ctx, requestID, txExternalId, options.Entity, queryOptions, inObject, options.Fields, options.UseCache, options.EmbedError, options.Validate, options.OutTrace, keepRLock); err != nil {
                if outObject == nil { // структуры с встроенной ошибкой нет - возвращаем просто ошибки
                    return nil, inFormat, err
                }
            }
        } else {
            // создать строку во внешнем сервисе
            if outObject, err = s.createSingleUnsafe(ctx, requestID, txExternalId, options.Entity, queryOptions, inObject, options.Fields, options.UseCache, options.EmbedError, options.Validate, options.OutTrace, keepRLock); err != nil {
                if outObject == nil { // структуры с встроенной ошибкой нет - возвращаем просто ошибки
                    return nil, inFormat, err
                }
            }
        }

        // сформируем ответ, возможно с уже встроенной ошибкой
        if outObject != nil {
            var errInner error
            outBuf, errInner = s.marshal(requestID, outObject.Value, "Create:"+entityName, options.OutFormat)
            if errInner != nil {
                _log.Debug("ERROR - marshal: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
                return nil, inFormat, errInner
            } else {
                _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
                return outBuf, options.OutFormat, err
            }
        } else {
            _log.Debug("ERROR: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
            return nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - empty outObject", entityName))
        }
    }
    return nil, inFormat, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entityName != '' {}", []interface{}{s, entityName}).PrintfError()
}

// createMultiUnsafe создать строки во внешнем сервисе
func (s *Service) createMultiUnsafe(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, queryOptions storage.QueryOptions, rowsIn *_meta.Object, outFields _meta.FieldsMap, useCache bool, embedError bool, validate bool, outTrace bool, keepRLock bool) (rowsOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entity != nil && rowsIn != nil {

        tic := time.Now()
        errors := _err.Errors{}

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        // Функция восстановления после паники в reflect
        defer func() {
            if r := recover(); r != nil {
                err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "createMultiUnsafe", entity.Name)
            }
        }()

        // На вход получаем только указатели на slice
        if rowsIn.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(rowsIn.ReflectValue).Kind() != reflect.Slice {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "rowsIn.Value must to be pointer to slice", []interface{}{rowsIn.ReflectValue.Kind().String(), reflect.Indirect(rowsIn.ReflectValue).Kind().String()}).PrintfError()
        }

        // Разрешено ли запрашивать
        if entity.Modify.CreateRestrict {
            return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to create", entity.Name))
        }

        // Сформировать выходную структуру - указатель на slice
        if rowsOut, err = s.newSliceRestrict(requestID, entity, outFields); err != nil {
            return nil, err
        }

        // Собственно slice, из которого будем считывать данные
        rowsInValue := reflect.Indirect(rowsIn.ReflectValue)
        // Собственно slice, в который будем вставлять
        rowsOutValue := reflect.Indirect(rowsOut.ReflectValue)

        // TODO - создавать в рамках одной транзакции ???
        // Обработаем все строки во входной структуре
        for i := 0; i < rowsInValue.Len(); i++ {
            var rowOut *_meta.Object

            rowInPtrValue := rowsInValue.Index(i).Addr() // указатель на текущую структуру

            rowIn := rowsIn.NewFromReflectValue(rowInPtrValue, false)
            rowsIn.AppendObject(rowIn)

            // создать строку во внешнем сервисе
            if rowOut, err = s.createSingleUnsafe(ctx, requestID, txExternalId, entity, queryOptions, rowIn, outFields, useCache, embedError, validate, outTrace, keepRLock); err != nil {

                // Если ошибки встраиваем, то добавить структуру ответа в общий список
                if embedError && rowOut != nil {
                    // добавляем в slice структуру из указателя - ошибки встроены
                    rowsOutValue.Set(reflect.Append(rowsOutValue, reflect.Indirect(rowOut.ReflectValue)))

                    ////rowOutType := reflect.TypeOf(reflect.Indirect(reflect.ValueOf(rowOut)).Interface()) // тип структуры в ответе
                    //if rowOut.StructType.AssignableTo(rowsOut.StructType) {
                    //	// добавляем в slice структуру из указателя - ошибки встроены
                    //	rowsOutValue.Set(reflect.Append(rowsOutValue, reflect.Indirect(rowOut.Value)))
                    //	//rowsOutValue.Set(reflect.Append(rowsOutValue, reflect.Indirect(reflect.ValueOf(rowOut))))
                    //} else {
                    //	// ошибка программы - не верный тип возврата
                    //	return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s'- createMultiUnsafe error: Incompatible Struct fields type, rowOut.StructType='%s', rowsOut.StructType='%s'", entity.Name, rowOut.StructType.String(), rowsOut.StructType.String())).PrintfError()
                    //}
                } else {
                    // Ошибки не встраиваем
                    errors.Append(requestID, err) // накапливаем ошибки
                }
            } else {
                // Успешная обработка - добавляем в slice структуру из указателя
                rowsOutValue.Set(reflect.Append(rowsOutValue, reflect.Indirect(rowOut.ReflectValue)))
            }
        }

        if len(errors) > 0 {
            _log.Debug("ERROR: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
            return nil, errors.Error(requestID, fmt.Sprintf("Create Multi Entity '%s' - ERROR", entity.Name))
        } else {
            _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
            return rowsOut, nil
        }
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && rowsIn != nil {}", []interface{}{s, entity, rowsIn}).PrintfError()
}

// createSingleUnsafe создать строку во внешнем сервисе
func (s *Service) createSingleUnsafe(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, queryOptions storage.QueryOptions, rowIn *_meta.Object, outFields _meta.FieldsMap, useCache bool, embedError bool, validate bool, outTrace bool, keepRLock bool) (rowOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entity != nil && rowIn != nil {

        tic := time.Now()
        errors := _err.Errors{} // Все ошибки накапливаем общем массиве
        keepLock := true

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        // На вход получаем только указатели на struct
        if rowIn.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(rowIn.ReflectValue).Kind() != reflect.Struct {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "rowIn.Value must to be pointer to struct", []interface{}{rowIn.ReflectValue.Kind().String(), reflect.Indirect(rowIn.ReflectValue).Kind()}).PrintfError()
        }

        // Разрешено ли создавать
        if entity.Modify.CreateRestrict {
            return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to create", entity.Name))
        }

        { // Предобработка - каскадная обработка, вычисления, валидация
            mess := _mes.Messages{}
            localErrors := _err.Errors{}

            // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
            if err = entity.SetXmlNameValueFromTag(rowIn); err != nil {
                errors.Append(requestID, err)
            }

            // В ходе предобработки нужно вычислить поля, перед их вставкой
            if err = s.processGet(ctx, requestID, txExternalId, entity, nil, rowIn, queryOptions, useCache, false, validate, outTrace, keepRLock, _meta.EXPR_ACTION_PUT, 1, 0, &mess, &localErrors); err != nil {
                return nil, err
            } else {
                errors.AppendErrors(requestID, localErrors)

                // Все ошибки накапливаем общем массиве
                if mess.HasAnyError() {
                    mesErrors := mess.GetMessages().Errors(outTrace, 3) // Соберем сообщения в набор ошибок
                    errors.AppendErrors(requestID, mesErrors)
                }
            }

        } // Предобработка - каскадная обработка, вычисления, валидация

        // TODO - Добавить признак по каким ключа проверять
        { // Проверка ключей
            mess := _mes.Messages{}

            for _, key := range entity.Keys {
                if key != nil {
                    exists, _, keyArgs, err := s.getByKeyUnsafe(ctx, requestID, txExternalId, entity, queryOptions, rowIn, key.FieldsMap(), useCache, false, false, outTrace, keepRLock, key)
                    if err != nil {
                        errors.Append(requestID, err)
                    } else {
                        // Найден дубль по ключу
                        if exists {
                            mes := _mes.NewTypedMessage(requestID, _mes.MES_API_DUPLICATE_VALUE_ON_KEY_ERROR, entity.Name, key.Name, key.FieldsString(), _meta.ArgsToString("','", keyArgs...))
                            mess.AddMessage(&mes)
                        }
                    }
                }
            }

            // Все ошибки накапливаем общем массиве
            if mess.HasAnyError() {
                localErrors := mess.GetMessages().Errors(outTrace, 3) // Соберем сообщения в набор ошибок
                errors.AppendErrors(requestID, localErrors)
            }
        } // Проверка ключей

        { // Поместить данные в cache или внешнего источника
            if len(errors) == 0 {
                var rowResult *_meta.Object

                if useCache {
                    // При использовании кэша будут созданы и возвращены все поля
                    if rowResult, err = s.createCacheSingle(ctx, requestID, txExternalId, entity, rowIn, outFields, keepLock); err != nil {
                        errors.Append(requestID, err)
                    } else {
                        if rowResult != nil {
                            // TODO - перенести после завершения транзакции, иначе в кэш невалидные записи

                            // Разблокировать запись в кэш
                            //if keepLock {
                            //	rowResult.Unlock()
                            //}

                            // TODO - вынести в общий блок rowInPtr и rowResultPtr
                            // Сформировать выходную структуру с нужным составом полей
                            if rowOut, err = s.newRowRestrict(requestID, entity, outFields); err != nil {
                                errors.Append(requestID, err)
                            } else {
                                // Скопируем только те поля, которые нужные в ответе
                                if err = entity.CopyStructByFieldName(rowResult, rowOut, outFields); err != nil {
                                    errors.Append(requestID, err)
                                }
                            }
                        }
                    }
                } else {
                    // При прямом создании возвращаются только запрошенные поля копировать не нужно
                    if rowResult, err = s.createExternalSingle(ctx, requestID, txExternalId, entity, rowIn, outFields); err != nil {
                        errors.Append(requestID, err)
                    } else {
                        rowOut = rowResult // копировать структуры не нужно, так как возвращаются только нужные поля
                    }
                }
            }
        } // Поместить данные в cache или внешнего источника

        { // Постобработка - каскадная обработка, вычисления, валидация
            if len(errors) == 0 {
                if rowOut != nil {
                    mess := _mes.Messages{}
                    localErrors := _err.Errors{}

                    // Пост обработка только для полей, которые нужно возвращать
                    if err = s.processGet(ctx, requestID, txExternalId, entity, rowIn, rowOut, queryOptions, useCache, false, validate, outTrace, keepRLock, _meta.EXPR_ACTION_GET, 1, 0, &mess, &localErrors); err != nil {
                        // TODO - если ошибки после создания?? откат транзакции?
                        return nil, err
                    } else {
                        errors.AppendErrors(requestID, localErrors)

                        // Все ошибки накапливаем общем массиве
                        if mess.HasAnyError() {
                            mesErrors := mess.GetMessages().Errors(outTrace, 3) // Соберем сообщения в набор ошибок
                            errors.AppendErrors(requestID, mesErrors)
                        }
                    }
                } else {
                    // ситуация крайне странная
                    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut != nil {}", []interface{}{rowOut}).PrintfError()
                }
            }
        } // Постобработка - каскадная обработка, вычисления, валидация

        if len(errors) > 0 {
            _log.Debug("ERROR: requestID, entityName, duration, errors", requestID, entity.Name, time.Now().Sub(tic), errors)
            resultErr := errors.Error(requestID, fmt.Sprintf("Create Single Entity '%s' - ERROR", entity.Name))

            if !embedError {
                return nil, resultErr // возвращаем обобщенную ошибку
            } else {
                if rowOut != nil {
                    // Встраиваем ошибки
                    if err = entity.SetErrorValue(rowOut, &errors); err != nil {
                        return nil, err
                    }
                    return rowOut, resultErr // возвращаем выходной объект со встроенной ошибкой и обобщенную ошибку
                } else {
                    if err = entity.SetErrorValue(rowIn, &errors); err != nil {
                        return nil, err
                    }

                    // TODO - вынести в общий блок rowInPtr и rowResultPtr
                    // Скопировать данные из rowInPtr - возвращаем только указанные поля
                    if rowInRestrict, err := s.newRowRestrict(requestID, entity, outFields); err != nil {
                        return nil, err
                    } else {
                        // Скопируем только те поля, которые нужные в ответе
                        if err = entity.CopyStructByFieldName(rowIn, rowInRestrict, outFields); err != nil {
                            return nil, err
                        }
                        return rowInRestrict, resultErr // возвращаем входной объект со встроенной ошибкой и обобщенную ошибку
                    }
                    // TODO - вынести в общий блок rowInPtr и rowResultPtr
                }
            }
        } else {
            // Успешная обработка
            if rowOut != nil {
                _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
                return rowOut, nil
            } else {
                // ситуация крайне странная
                return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut != nil {}", []interface{}{rowOut}).PrintfError()
            }
        }
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && rowIn != nil {}", []interface{}{s, entity, rowIn}).PrintfError()
}

// createCacheSingle создать строку во внешнем сервисе
func (s *Service) createCacheSingle(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, rowIn *_meta.Object, outFields _meta.FieldsMap, keepLock bool) (rowOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entity != nil && rowIn != nil {

        tic := time.Now()

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        // Создадим во внешнем сервисе и вернем ВСЕ поля
        if rowOut, err = s.createExternalSingle(ctx, requestID, txExternalId, entity, rowIn, nil); err != nil {
            return nil, err
        }

        // Добавим считанные данные в cache
        if rowOut != nil {
            // TODO - блокировки перенести на уровень выше
            //// Заблокируем объект - теперь его можно использовать на чтение
            //rowOut.Lock()

            // В кэш сохраняем все поля из внешнего сервиса со всеми ключами
            if err = s.cacheSetRowUnsafe(entity, nil, rowOut); err != nil {
                //rowOut.Unlock()
                return nil, err
            }

            // Не держать блокировку текущего объекта
            //if !keepLock {
            //	rowOut.Unlock()
            //}
        }

        _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

        return rowOut, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && rowIn != nil {}", []interface{}{s, entity, rowIn}).PrintfError()
}

// createExternalSingle создать строку во внешнем сервисе
func (s *Service) createExternalSingle(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, rowIn *_meta.Object, outFields _meta.FieldsMap) (rowOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entity != nil && rowIn != nil {

        tic := time.Now()

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        if entity.StorageName == "" {
            return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - empty 'storage_name'", entity.Name))
        }

        strg, err := s.getStorage(entity.StorageName)
        if err != nil {
            return nil, err
        }

        if rowOut, err = s.newRowRestrict(requestID, entity, outFields); err != nil {
            return nil, err
        }

        // создать строку и получить назад указанные поля из БД
        if err = strg.Create(ctx, requestID, txExternalId, rowIn, rowOut); err != nil {
            return nil, err
        }

        // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
        if err = entity.SetXmlNameValueFromTag(rowOut); err != nil {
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
        //	var queryOptions = make(storage.QueryOptions)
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
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && rowIn != nil {}", []interface{}{s, entity, rowIn}).PrintfError()
}
