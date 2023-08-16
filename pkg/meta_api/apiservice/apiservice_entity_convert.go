package apiservice

import (
    "context"
    "fmt"
    _metrics "github.com/romapres2010/meta_api/pkg/common/metrics"
    "reflect"
    "strings"
    "time"

    _ctx "github.com/romapres2010/meta_api/pkg/common/ctx"
    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _mes "github.com/romapres2010/meta_api/pkg/common/message"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
    _recover "github.com/romapres2010/meta_api/pkg/common/recover"
)

// ConvertMarshal преобразовать между сущностями
func (s *Service) ConvertMarshal(ctx context.Context, entityName string, inBuf []byte, inFormat string, inQueryOptions _meta.QueryOptions) (outBuf []byte, outFormat string, err error) {
    requestID := _ctx.FromContextHTTPRequestID(ctx) // RequestID передается через context

    if s != nil && s.storageMap != nil && entityName != "" {

        //var queryOptionsParse *QueryOptionsParse
        var entity *_meta.Entity
        var processOptions *_meta.Options
        var inFields _meta.FieldsMap
        var inObject *_meta.Object
        var outObject *_meta.Object
        var queryOptions = inQueryOptions.Copy()

        tic := time.Now()

        _log.Debug("START: requestID, entityName", requestID, entityName)

        // Meta может меняться в online - повесим запрет на чтение
        s.metaRLock()
        defer s.metaRUnLock()

        if entity = s.getEntityUnsafe(entityName); entity == nil {
            return nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity with name '%s' does not exists", entityName)).PrintfError()
        }

        //if queryOptionsParse, processOptions, err = s.parseQueryOptions(ctx, requestID, entityName, inFormat, queryOptions); err != nil {
        //    return nil, inFormat, err
        //}

        if processOptions, err = s.parseQueryOptions2(requestID, entity, nil, queryOptions); err != nil {
            return nil, inFormat, err
        }

        if processOptions.FromEntity == nil {
            return nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - query parameter '%s' does not defined - can not convert", entity.Name, s.cfg.QueryOption.FromEntity)).PrintfError()
        }

        //// Разрешено ли вставлять
        //if entity.Modify.CreateRestrict {
        //	return nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to create", entity.Name)).PrintfError()
        //}

        if processOptions.MultiRow {
            // Распарсить многострочный запрос в формате FromEntity
            if inObject, err = s.unmarshalMulti(requestID, processOptions.FromEntity, processOptions, inBuf, inFormat, processOptions.IgnoreExtraField); err != nil {
                return nil, inFormat, err
            }
        } else {
            // Распарсить однострочный запрос в формате FromEntity
            if inObject, err = s.unmarshalSingle(requestID, processOptions.FromEntity, processOptions, inBuf, inFormat, processOptions.IgnoreExtraField); err != nil {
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
                            refKeyFields = append(refKeyFields, ref.GetTagName(processOptions.NameFormat, true)+"."+toKeyField.GetTagName(processOptions.NameFormat, true))
                        }
                    }
                }
            }
            queryOptions[s.cfg.QueryOption.Fields] = refFieldsName + strings.Join(refKeyFields, ",")
        } // для ссылочных полей добавим ограничение - считывать только ключи

        if processOptions.MultiRow {
            // конвертировать массив строк
            if outObject, err = s.convertMultiUnsafe(ctx, requestID, processOptions.FromEntity, processOptions, entity, queryOptions, inObject, processOptions.Fields); err != nil {
                if outObject == nil { // структуры с встроенной ошибкой нет - возвращаем просто ошибки
                    return nil, inFormat, err
                }
            }
        } else {
            // конвертировать строку
            if outObject, err = s.convertSingleUnsafe(ctx, requestID, processOptions.FromEntity, processOptions, entity, queryOptions, inObject, processOptions.Fields); err != nil {
                if outObject == nil { // структуры с встроенной ошибкой нет - возвращаем просто ошибки
                    return nil, inFormat, err
                }
            }
        }

        //outObject = inObject

        // сформируем ответ, возможно с уже встроенной ошибкой
        if outObject != nil {
            var errInner error
            outBuf, errInner = s.marshal(requestID, outObject.Value, "Convert", entityName, processOptions.OutFormat)
            if errInner != nil {
                _log.Debug("ERROR - marshal: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
                return nil, inFormat, errInner
            } else {
                _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
                return outBuf, processOptions.OutFormat, err
            }
        } else {
            _log.Debug("ERROR: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
            return nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - empty outObject", entityName))
        }
    }
    return nil, inFormat, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entityName != '' {}", []interface{}{s, entityName}).PrintfError()
}

func (s *Service) convertMultiUnsafe(ctx context.Context, requestID uint64, entityIn *_meta.Entity, processOptions *_meta.Options, entityOut *_meta.Entity, queryOptions _meta.QueryOptions, rowsIn *_meta.Object, outFields _meta.FieldsMap) (rowsOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entityIn != nil && entityOut != nil && rowsIn != nil && processOptions != nil {

        tic := time.Now()
        errors := _err.Errors{}

        _log.Debug("START: requestID, entityName", requestID, entityOut.Name)

        // Функция восстановления после паники в reflect
        defer func() {
            if r := recover(); r != nil {
                rowsOut = nil
                err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "convertMultiUnsafe", entityOut.Name)
            }
        }()

        // На вход получаем только указатели на slice
        if rowsIn.RV.Kind() != reflect.Ptr || reflect.Indirect(rowsIn.RV).Kind() != reflect.Slice {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "rowsIn.Value must to be pointer to slice", []interface{}{rowsIn.RV.Kind().String(), reflect.Indirect(rowsIn.RV).Kind().String()}).PrintfError()
        }

        // Разрешено ли запрашивать
        if entityOut.Modify.CreateRestrict {
            return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to create", entityOut.Name))
        }

        // Собственно slice, из которого будем считывать данные
        rowsInRV := reflect.Indirect(rowsIn.RV)
        rowsInRVLen := rowsInRV.Len()

        // Сформировать выходную структуру - указатель на slice
        if rowsOut, err = s.newSliceRestrict(requestID, entityOut, outFields, processOptions, 0, rowsInRVLen); err != nil {
            return nil, err
        }
        // Собственно slice, в который будем вставлять
        rowsOutRV := reflect.Indirect(rowsOut.RV)

        // Обработаем все строки во входном наборе
        for i := 0; i < rowsInRVLen; i++ {
            var rowOut *_meta.Object

            rowInPtrRV := rowsInRV.Index(i) // указатель на текущий элемент массива

            rowIn := rowsIn.NewFromRV(rowInPtrRV, false)
            rowsIn.AppendObject(rowIn)

            // создать строку во внешнем сервисе
            if rowOut, err = s.convertSingleUnsafe(ctx, requestID, entityIn, processOptions, entityOut, queryOptions, rowIn, outFields); err != nil {

                // Если ошибки встраиваем, то добавить структуру ответа в общий список
                if processOptions.EmbedError && rowOut != nil {
                    // добавляем в slice структуру из указателя - ошибки встроены
                    rowsOutRV.Set(reflect.Append(rowsOutRV, rowOut.RV))
                } else {
                    // Ошибки не встраиваем
                    errors.Append(requestID, err) // накапливаем ошибки
                }
            } else {
                // Успешная обработка - добавляем в slice структуру из указателя
                rowsOutRV.Set(reflect.Append(rowsOutRV, rowOut.RV))
            }
        }

        _metrics.IncMetaCountVec("ConvertMulti", entityIn.Name)
        _metrics.AddMetaDurationVec("ConvertMulti", entityIn.Name, time.Now().Sub(tic))
        _metrics.AddMetaDuration(time.Now().Sub(tic))

        if len(errors) > 0 {
            _log.Debug("ERROR: requestID, entityName, duration", requestID, entityOut.Name, time.Now().Sub(tic))
            return nil, errors.Error(requestID, fmt.Sprintf("Create Multi Entity '%s' - ERROR", entityOut.Name))
        } else {
            _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entityOut.Name, time.Now().Sub(tic))
            return rowsOut, nil
        }
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entityIn != nil && entityOut != nil && rowsIn != nil && processOptions != nil {}", []interface{}{s, entityIn, entityOut, rowsIn, processOptions}).PrintfError()
}

func (s *Service) convertSingleUnsafe(ctx context.Context, requestID uint64, entityIn *_meta.Entity, processOptions *_meta.Options, entityOut *_meta.Entity, queryOptions _meta.QueryOptions, rowIn *_meta.Object, outFields _meta.FieldsMap) (rowOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entityIn != nil && entityOut != nil && rowIn != nil && processOptions != nil {

        tic := time.Now()
        errors := _err.Errors{} // Все ошибки накапливаем общем массиве
        //keepLock := true

        _log.Debug("START: requestID, entityName", requestID, entityOut.Name)

        // На вход получаем только указатели на struct
        if rowIn.RV.Kind() != reflect.Ptr || reflect.Indirect(rowIn.RV).Kind() != reflect.Struct {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "rowIn.Value must to be pointer to struct", []interface{}{rowIn.RV.Kind().String(), reflect.Indirect(rowIn.RV).Kind()}).PrintfError()
        }

        //// Разрешено ли создавать
        //if entityOut.Modify.CreateRestrict {
        //	return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to create", entityOut.Name))
        //}

        { // Предобработка - каскадная обработка, вычисления, валидация
            mess := _mes.Messages{}
            localErrors := _err.Errors{}

            // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
            if err = rowIn.SetXmlNameValueFromTag(); err != nil {
                errors.Append(requestID, err)
            }

            // В ходе предобработки нужно вычислить поля, перед их вставкой
            if err = s.processPrePut(ctx, requestID, nil, rowIn, queryOptions, _meta.EXPR_ACTION_PRE_PUT, -1, -1, &mess, &localErrors); err != nil {
                return nil, err
            } else {
                errors.AppendErrors(requestID, localErrors)

                // Все ошибки накапливаем общем массиве
                if mess.HasAnyError() {
                    mesErrors := mess.GetMessages().Errors(processOptions.OutTrace, 3) // Соберем сообщения в набор ошибок
                    errors.AppendErrors(requestID, mesErrors)
                }
            }

        } // Предобработка - каскадная обработка, вычисления, валидация

        if outFields != nil {
            // Сформировать выходную структуру с нужным составом полей
            if rowOut, err = s.newRowRestrict(requestID, entityOut, outFields, processOptions); err != nil {
                errors.Append(requestID, err)
            } else {
                // Скопируем только те поля, которые нужные в ответе
                if err = entityOut.CopyStruct(rowIn, rowOut, outFields); err != nil {
                    errors.Append(requestID, err)
                }
            }
        } else {
            rowOut = rowIn
        }

        // TODO - проверка что ключи Association и Composition совпадают с у родителей и детей

        //// TODO - Добавить признак по каким ключа проверять
        //{ // Проверка ключей
        //	mess := _mes.Messages{}
        //
        //	for _, key := range entityIn.Keys {
        //		if key != nil {
        //			exists, _, keyArgs, err := s.getByKeyUnsafe(ctx, requestID, txExternalId, entityIn, queryOptions, rowIn, key.FieldsMap(), useCache, false, false, outTrace, keepRLock, key)
        //			if err != nil {
        //				errors.Append(requestID, err)
        //			} else {
        //				// Найден дубль по ключу
        //				if exists {
        //					mes := _mes.NewTypedMessage(requestID, _mes.MES_API_DUPLICATE_VALUE_ON_KEY_ERROR, entityIn.Name, key.Name, key.FieldsString(), _meta.ArgsToString("','", keyArgs...))
        //					mess.AddMessage(&mes)
        //				}
        //			}
        //		}
        //	}
        //
        //	// Все ошибки накапливаем общем массиве
        //	if mess.HasAnyError() {
        //		localErrors := mess.GetMessages().Errors(outTrace, 3) // Соберем сообщения в набор ошибок
        //		errors.AppendErrors(requestID, localErrors)
        //	}
        //} // Проверка ключей

        //{ // Конвертировать данные
        //    if len(errors) == 0 {
        //        var rowResult *_meta.Object
        //
        //        if useCache {
        //            // При использовании кэша будут созданы и возвращены все поля
        //            if rowResult, err = s.convertCacheSingle(ctx, requestID, txExternalId, entityIn, entityOut, rowIn, outFields, keepLock); err != nil {
        //                errors.Append(requestID, err)
        //            } else {
        //                if rowResult != nil {
        //                    // TODO - перенести после завершения транзакции, иначе в кэш невалидные записи
        //
        //                    // Разблокировать запись в кэш
        //                    //if keepLock {
        //                    //	rowResult.Unlock()
        //                    //}
        //
        //                    // TODO - вынести в общий блок rowInPtr и rowResultPtr
        //                    // Сформировать выходную структуру с нужным составом полей
        //                    if rowOut, err = s.newRowRestrict(requestID, entityOut, outFields); err != nil {
        //                        errors.Append(requestID, err)
        //                    } else {
        //                        // Скопируем только те поля, которые нужные в ответе
        //                        if err = entityOut.CopyStruct(rowResult, rowOut, outFields); err != nil {
        //                            errors.Append(requestID, err)
        //                        }
        //                    }
        //                }
        //            }
        //        } else {
        //            // При прямом создании возвращаются только запрошенные поля копировать не нужно
        //            if rowResult, err = s.convertExternalSingle(ctx, requestID, txExternalId, entityIn, entityOut, rowIn, outFields); err != nil {
        //                errors.Append(requestID, err)
        //            } else {
        //                rowOut = rowResult // копировать структуры не нужно, так как возвращаются только нужные поля
        //            }
        //        }
        //    }
        //} // Конвертировать данные

        //{ // Постобработка - каскадная обработка, вычисления, валидация
        //	if len(errors) == 0 {
        //		if rowOut != nil {
        //			mess := _mes.Messages{}
        //			localErrors := _err.Errors{}
        //
        //			// Пост обработка только для полей, которые нужно возвращать
        //			if err = s.processGet(ctx, requestID, rowIn, rowOut, queryOptions, _meta.EXPR_ACTION_GET, 1, 0, &mess, &localErrors); err != nil {
        //				// TODO - если ошибки после создания?? откат транзакции?
        //				return nil, err
        //			} else {
        //				errors.AppendErrors(requestID, localErrors)
        //
        //				// Все ошибки накапливаем общем массиве
        //				if mess.HasAnyError() {
        //					mesErrors := mess.GetMessages().Errors(processOptions.OutTrace, 3) // Соберем сообщения в набор ошибок
        //					errors.AppendErrors(requestID, mesErrors)
        //				}
        //			}
        //		} else {
        //			// ситуация крайне странная
        //			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut != nil {}", []interface{}{rowOut}).PrintfError()
        //		}
        //	}
        //} // Постобработка - каскадная обработка, вычисления, валидация

        _metrics.IncMetaCountVec("ConvertSingle", entityIn.Name)
        _metrics.AddMetaDurationVec("ConvertSingle", entityIn.Name, time.Now().Sub(tic))
        _metrics.AddMetaDuration(time.Now().Sub(tic))

        if len(errors) > 0 {
            _log.Debug("ERROR: requestID, entityName, duration, errors", requestID, entityOut.Name, time.Now().Sub(tic), errors)
            resultErr := errors.Error(requestID, fmt.Sprintf("Create Single Entity '%s' - ERROR", entityOut.Name))

            if !processOptions.EmbedError {
                return nil, resultErr // возвращаем обобщенную ошибку
            } else {
                if rowOut != nil {
                    // Встраиваем ошибки
                    if err = rowOut.SetErrorValue(&errors); err != nil {
                        return nil, err
                    }
                    return rowOut, resultErr // возвращаем выходной объект со встроенной ошибкой и обобщенную ошибку
                } else {
                    if err = rowIn.SetErrorValue(&errors); err != nil {
                        return nil, err
                    }

                    // TODO - вынести в общий блок rowInPtr и rowResultPtr
                    // Скопировать данные из rowInPtr - возвращаем только указанные поля
                    if rowInRestrict, err := s.newRowRestrict(requestID, entityOut, outFields, processOptions); err != nil {
                        return nil, err
                    } else {
                        // Скопируем только те поля, которые нужные в ответе
                        if err = entityOut.CopyStruct(rowIn, rowInRestrict, outFields); err != nil {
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
                _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entityOut.Name, time.Now().Sub(tic))
                return rowOut, nil
            } else {
                // ситуация крайне странная
                return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut != nil {}", []interface{}{rowOut}).PrintfError()
            }
        }
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entityIn != nil  && entityOut != nil && rowIn != nil && processOptions != nil {}", []interface{}{s, entityIn, entityOut, rowIn, processOptions}).PrintfError()
}

func (s *Service) convertCacheSingle(ctx context.Context, requestID uint64, entityIn *_meta.Entity, processOptions *_meta.Options, entityOut *_meta.Entity, rowIn *_meta.Object, outFields _meta.FieldsMap) (rowOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entityIn != nil && entityOut != nil && rowIn != nil && processOptions != nil {

        tic := time.Now()

        _log.Debug("START: requestID, entityName", requestID, entityOut.Name)

        // Создадим во внешнем сервисе и вернем ВСЕ поля
        if rowOut, err = s.convertExternalSingle(ctx, requestID, entityIn, processOptions, entityOut, rowIn, nil); err != nil {
            return nil, err
        }

        //// Добавим считанные данные в cache
        //if rowOut != nil {
        //	// TODO - блокировки перенести на уровень выше
        //	//// Заблокируем объект - теперь его можно использовать на чтение
        //	//rowOut.Lock()
        //
        //	// В кэш сохраняем все поля из внешнего сервиса со всеми ключами
        //	if err = s.cacheSetRowUnsafe(entityOut, nil, rowOut); err != nil {
        //		//rowOut.Unlock()
        //		return nil, err
        //	}
        //
        //	// Не держать блокировку текущего объекта
        //	//if !keepLock {
        //	//	rowOut.Unlock()
        //	//}
        //}

        _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entityOut.Name, time.Now().Sub(tic))

        return rowOut, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "f s != nil && s.storageMap != nil && entityIn != nil && entityOut != nil && rowIn != nil && processOptions != nil {}", []interface{}{s, entityIn, entityOut, rowIn, processOptions}).PrintfError()
}

func (s *Service) convertExternalSingle(ctx context.Context, requestID uint64, entityIn *_meta.Entity, processOptions *_meta.Options, entityOut *_meta.Entity, rowIn *_meta.Object, outFields _meta.FieldsMap) (rowOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entityIn != nil && entityOut != nil && rowIn != nil && processOptions != nil {

        tic := time.Now()

        _log.Debug("START: requestID, entityName", requestID, entityOut.Name)

        //if entityOut.StorageName == "" {
        //	return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - empty 'storage_name'", entityOut.Name))
        //}
        //
        //strg, err := s.getStorage(entityOut.StorageName)
        //if err != nil {
        //	return nil, err
        //}

        rowOut = rowIn

        //if rowOut, err = s.newRowRestrict(requestID, entityOut, outFields); err != nil {
        //	return nil, err
        //}

        //if entityIn == entityOut {
        //	// Скопируем только те поля, которые нужные в ответе
        //	if err = entityOut.CopyStruct(rowIn, rowOut, outFields); err != nil {
        //		return nil, err
        //	}
        //}

        //// создать строку и получить назад указанные поля из БД
        //if err = strg.Create(ctx, requestID, txExternalId, rowIn, rowOut); err != nil {
        //	return nil, err
        //}

        // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
        if err = rowOut.SetXmlNameValueFromTag(); err != nil {
            return nil, err
        }

        _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entityOut.Name, time.Now().Sub(tic))

        return rowOut, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entityIn != nil && entityOut != nil && rowIn != nil && processOptions != nil {}", []interface{}{s, entityIn, entityOut, rowIn, processOptions}).PrintfError()
}
