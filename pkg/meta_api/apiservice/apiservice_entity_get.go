package apiservice

import (
    "context"
    "fmt"
    _metrics "github.com/romapres2010/meta_api/pkg/common/metrics"
    "time"

    _ctx "github.com/romapres2010/meta_api/pkg/common/ctx"
    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
)

// GetMarshal извлечь данные и преобразовать в JSON / XML / YAML / XLS
func (s *Service) GetMarshal(ctx context.Context, entityName string, inFormat string, queryOptions _meta.QueryOptions, keyArgs ...interface{}) (exists bool, outBuf []byte, outFormat string, err error) {
    requestID := _ctx.FromContextHTTPRequestID(ctx) // RequestID передается через context

    if s != nil && s.storageMap != nil && entityName != "" {

        var localCtx = s.WithOptionsCache(ctx) // Создадим новый контекст и встроим в него OptionsCache
        var entity *_meta.Entity
        var options *_meta.Options
        var outObject *_meta.Object

        tic := time.Now()

        _log.Debug("START: requestID, entityName", requestID, entityName)

        // Meta может меняться в online - повесим запрет на чтение
        s.metaRLock()
        defer s.metaRUnLock()

        if entity = s.getEntityUnsafe(entityName); entity == nil {
            return false, nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity with name '%s' does not exists", entityName)).PrintfError()
        }

        if options, err = s.parseQueryOptions(localCtx, requestID, entity.Name, entity, nil, queryOptions, nil); err != nil {
            return false, nil, inFormat, err
        }

        // Разрешено ли запрашивать
        if entity.Modify.RetrieveRestrict {
            return false, nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to retrieve", entity.Name)).PrintfError()
        }

        if entity.PKKey() == nil {
            return false, nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' Key with 'key.type'='PK' was not defined", entity.Name))
        }

        if len(entity.PKKey().Fields()) != len(keyArgs) {
            return false, nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' Key '%s' with 'key.type'='PK' - incorrect number of arguments, expected '%v' recieved '%v'", entity.Name, entity.PKKey().Name, len(entity.PKKey().Fields()), len(keyArgs)))
        }

        // Найти в cache или считать из внешнего сервиса
        if exists, outObject, err = s.Get(localCtx, requestID, entity, options, options.CascadeUp, options.CascadeDown, entity.PKKey(), keyArgs...); err != nil {
            if outObject == nil { // структуры с встроенной ошибкой нет - возвращаем просто ошибки
                return false, nil, inFormat, err
            }
        }

        //// Разблокировать запись в кэш
        //if queryOptionsParse.UseCache && keepRLock {
        //	outObject.RUnlock()
        //}

        // сформируем ответ, возможно с уже встроенной ошибкой
        if outObject != nil {
            var errInner error
            outBuf, errInner = s.marshal(requestID, outObject.Value, "Get", entityName, options.Global.OutFormat)
            if errInner != nil {
                _log.Debug("ERROR - marshal: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
                return false, nil, inFormat, errInner
            } else {
                if exists {
                    _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
                    return true, outBuf, options.Global.OutFormat, nil
                } else {
                    _log.Debug("ERROR EMBEDDED: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
                    return false, outBuf, options.Global.OutFormat, err
                }
            }
        } else {
            if err != nil {
                _log.Debug("ERROR: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
                return false, nil, options.Global.OutFormat, err
            } else {
                _log.Debug("SUCCESS - NOT FOUND: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
                return false, nil, options.Global.OutFormat, nil
            }
        }
    }
    return false, nil, inFormat, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entityName != '' {}", []interface{}{s, entityName}).PrintfError()
}

// Get извлечь данные в struct - только запрошенные поля
func (s *Service) Get(ctx context.Context, requestID uint64, entity *_meta.Entity, options *_meta.Options, cascadeUp int, cascadeDown int, key *_meta.Key, keyArgs ...interface{}) (exists bool, rowOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entity != nil && options != nil && key != nil {

        tic := time.Now()
        errors := _err.Errors{}

        _log.Debug("START: requestID, entityName, keyName, keyArgs", requestID, entity.Name, key.Name, keyArgs)

        // Разрешено ли запрашивать
        if entity.Modify.RetrieveRestrict {
            return false, nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to retrieve", entity.Name)).PrintfError()
        }

        // Проверить если все аргументы пустые - то сразу отказ
        if _meta.ArgsAllEmpty(keyArgs) {
            return false, nil, nil
        }

        // TODO - начать транзакцию на чтение, если txExternalId == 0

        // Найти в cache или считать из внешнего сервиса
        exists, rowOut, err = s.getUnsafe(ctx, requestID, entity, options, cascadeUp, cascadeDown, key, keyArgs...)
        if err != nil {
            errors.Append(requestID, err)
        }

        { // Постобработка - каскадная обработка, вычисления, валидация
            if exists {
                if rowOut != nil {
                    if err = s.processPost(requestID, rowOut, _meta.EXPR_ACTION_POST_GET, true, true, true); err != nil {
                        errors.Append(requestID, err)
                    }
                } else {
                    // ситуация крайне странная
                    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut != nil {}", []interface{}{rowOut}).PrintfError()
                }
            }
        } // Постобработка - каскадная обработка, вычисления, валидация

        _metrics.IncMetaCountVec("Get", entity.Name)
        _metrics.AddMetaDurationVec("Get", entity.Name, time.Now().Sub(tic))
        _metrics.AddMetaDuration(time.Now().Sub(tic))

        if len(errors) > 0 {
            _log.Debug("ERROR: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
            return false, nil, errors.Error(requestID, fmt.Sprintf("Entity '%s' Key '%s'['%s']=['%s'] - error get", entity.Name, key.Name, key.FieldsString(), _meta.ArgsToString("','", keyArgs...)))
        } else {
            _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
            return exists, rowOut, nil
        }
    }
    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && options != nil  && key != nil {}", []interface{}{s, entity, options, key}).PrintfError()
}

// getUnsafe извлечь данные в struct - только запрошенные поля
func (s *Service) getUnsafe(ctx context.Context, requestID uint64, entity *_meta.Entity, options *_meta.Options, cascadeUp int, cascadeDown int, key *_meta.Key, keyArgs ...interface{}) (exists bool, rowOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entity != nil && options != nil && key != nil {

        tic := time.Now()
        errors := _err.Errors{}

        _log.Debug("START: requestID, entityName, keyName, keyArgs", requestID, entity.Name, key.Name, keyArgs)

        // Разрешено ли запрашивать
        if entity.Modify.RetrieveRestrict {
            return false, nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to retrieve", entity.Name)).PrintfError()
        }

        // Проверить если все аргументы пустые - то сразу отказ
        if _meta.ArgsAllEmpty(keyArgs) {
            return false, nil, nil
        }

        { // Извлечь из cache или внешнего источника
            var rowResult *_meta.Object

            if options.Global.UseCache {
                // Найти в cache или считать из внешнего сервиса все поля
                // Найденная запись будет заблокирована на чтение до завершения текущей операции
                exists, rowResult, err = s.getCache(ctx, requestID, entity, options, key, keyArgs...)
                if err != nil {
                    errors.Append(requestID, err)
                } else {
                    if exists && rowResult != nil {
                        //if options.Fields != nil {
                        // TODO - копировать при извлечении нужно всегда, чтобы не менялись данные в cache

                        // Сформировать выходную структуру
                        if rowOut, err = s.newRowRestrict(requestID, entity, options); err != nil {
                            errors.Append(requestID, err)
                        } else {
                            // Скопируем только те поля, которые нужные в ответе
                            _log.Debug("Deep CopyField Struct: entityName", entity.Name)
                            if err = entity.CopyObjectStruct(rowResult, rowOut, options.Fields); err != nil {
                                errors.Append(requestID, err)
                            }
                        }
                        //} else {
                        //	rowOut = rowResult // копировать структуры не нужно
                        //}
                    }
                }
            } else {
                exists, rowResult, err = s.getExternal(ctx, requestID, entity, options, key, keyArgs...)
                if err != nil {
                    errors.Append(requestID, err)
                } else {
                    if exists && rowResult != nil {
                        rowOut = rowResult // копировать структуры не нужно, так как возвращаются только нужные поля
                    }
                }
            }
        } // Извлечь из cache или внешнего источника

        { // После извлечения - вычисления, валидация, без каскадной обработки
            if len(errors) == 0 {
                if exists {
                    if rowOut != nil {
                        //mess := _mes.Messages{}
                        //localErrors := _err.Errors{}

                        // Пост обработка только для полей, которые нужно возвращать
                        //if err = s.processGet(ctx, requestID, nil, rowOut, _meta.EXPR_ACTION_POST_FETCH, 0, 0, false, true, &mess, &localErrors); err != nil {
                        if err = s.processGet(ctx, requestID, nil, rowOut, _meta.EXPR_ACTION_POST_FETCH, 0, 0, false, true); err != nil {
                            errors.Append(requestID, err)
                            //return false, nil, err
                            //} else {
                            //    errors.AppendErrors(requestID, localErrors)
                            //
                            //    // Все ошибки накапливаем общем массиве
                            //    if mess.HasAnyError() {
                            //        mesErrors := mess.GetMessages().Errors(options.Global.OutTrace, 3) // Соберем сообщения в набор ошибок
                            //        errors.AppendErrors(requestID, mesErrors)
                            //    }
                        }
                    } else {
                        // ситуация крайне странная
                        return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut != nil {}", []interface{}{rowOut}).PrintfError()
                    }
                }
            }
        } // После извлечения - вычисления, валидация, без каскадной обработки

        { // Постобработка - каскадная обработка, вычисления, валидация
            if len(errors) == 0 {
                if exists {
                    if rowOut != nil {
                        //mess := _mes.Messages{}
                        //localErrors := _err.Errors{}

                        // Пост обработка только для полей, которые нужно возвращать
                        //if err = s.processGet(ctx, requestID, nil, rowOut, _meta.EXPR_ACTION_INSIDE_GET, cascadeUp, cascadeDown, rowOut.Options.Global.Validate, true, &mess, &localErrors); err != nil {
                        if err = s.processGet(ctx, requestID, nil, rowOut, _meta.EXPR_ACTION_INSIDE_GET, cascadeUp, cascadeDown, rowOut.Options.Global.Validate, true); err != nil {
                            errors.Append(requestID, err)
                            //// TODO - подумать место, где разблокировать
                            //return false, nil, err
                            //} else {
                            //    errors.AppendErrors(requestID, localErrors)
                            //
                            //    // Все ошибки накапливаем общем массиве
                            //    if mess.HasAnyError() {
                            //        mesErrors := mess.GetMessages().Errors(options.Global.OutTrace, 3) // Соберем сообщения в набор ошибок
                            //        errors.AppendErrors(requestID, mesErrors)
                            //    }
                            //
                            //    // TODO - подумать место, где разблокировать
                            //    //// Разблокировать запись в кэш
                            //    //if useCache && keepRLock {
                            //    //	rowOut.RUnlock()
                            //    //}
                        }
                    } else {
                        // ситуация крайне странная
                        return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut != nil {}", []interface{}{rowOut}).PrintfError()
                    }
                }
            }
        } // Постобработка - каскадная обработка, вычисления, валидация

        if len(errors) > 0 {
            _log.Debug("ERROR: requestID, entityName, keyName, keyArgs, duration", requestID, entity.Name, key.Name, keyArgs, time.Now().Sub(tic))
            resultErr := errors.Error(requestID, fmt.Sprintf("Get Single Entity '%s' - ERROR", entity.Name))

            if !options.Global.EmbedError {
                _log.Debug("ERROR: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
                return false, nil, resultErr // возвращаем обобщенную ошибку
            } else {
                if rowOut != nil {
                    // Встраиваем ошибки
                    if err = rowOut.SetErrorValue(&errors); err != nil {
                        return false, nil, err
                    }
                    _log.Debug("ERROR EMBEDDED: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
                    return false, rowOut, resultErr // возвращаем выходной объект со встроенной ошибкой и обобщенную ошибку
                } else {
                    // Встраивать некуда
                    _log.Debug("ERROR: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
                    return false, nil, resultErr // возвращаем обобщенную ошибку
                }
            }

        } else {
            // Ошибок нет, но данных может и не быть
            if exists {
                _log.Debug("SUCCESS: requestID, entityName, keyName, keyArgs, duration", requestID, entity.Name, key.Name, keyArgs, time.Now().Sub(tic))
                return true, rowOut, nil
            } else {
                _log.Debug("SUCCESS - NOT FOUND: requestID, entityName, keyName, keyArgs, duration", requestID, entity.Name, key.Name, keyArgs, time.Now().Sub(tic))
                return false, nil, nil
            }
        }

    }
    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && options != nil  && key != nil {}", []interface{}{s, entity, options, key}).PrintfError()
}

// getByKeyUnsafe считать поля ключа
func (s *Service) getByKeyUnsafe(ctx context.Context, requestID uint64, entity *_meta.Entity, options *_meta.Options, rowIn *_meta.Object, key *_meta.Key) (exists bool, rowOut *_meta.Object, keyArgs []interface{}, err error) {
    if s != nil && s.storageMap != nil && entity != nil && rowIn != nil && key != nil && options != nil {

        tic := time.Now()

        // Разрешено ли запрашивать
        if entity.Modify.RetrieveRestrict {
            return false, nil, nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to retrieve", entity.Name)).PrintfError()
        }

        // Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
        keyArgs, err = rowIn.KeyFieldsValue(key)
        if err != nil {
            return false, nil, nil, err
        } else {
            // Найти в cache или считать из внешнего сервиса, возврат только полей ключа
            exists, rowOut, err = s.getUnsafe(ctx, requestID, entity, options, 0, 0, key, keyArgs...)
            if err != nil {
                return false, nil, nil, err
            }
        }

        _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

        return exists, rowOut, keyArgs, nil
    }
    return false, nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && rowIn != nil  && key != nil && options != nil {}", []interface{}{s, entity, rowIn, key}).PrintfError()
}

// getCache извлечь данные в struct - все поля
func (s *Service) getCache(ctx context.Context, requestID uint64, entity *_meta.Entity, options *_meta.Options, key *_meta.Key, keyArgs ...interface{}) (exists bool, rowOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entity != nil && options != nil {

        tic := time.Now()
        cacheHit := false

        _log.Debug("START: requestID, entityName, keyName, keyArgs", requestID, entity.Name, key.Name, keyArgs)

        // Ищем в cache - там содержится полный набор полей
        if cacheHit, rowOut, err = s.cacheGetRowUnsafeByKey(entity, key, options.Global.KeepLock, keyArgs...); cacheHit {
            //_log.Info("START - found in cache: requestID, entityName, keyName, keyArgs, object.Value", requestID, entity.Name, key.Name, keyArgs, &rowOut.Value)
            return true, rowOut, nil
            //} else {
            //	_log.Info("START - NOT FOUND in cache: requestID, entityName, keyName, keyArgs", requestID, entity.Name, key.Name, keyArgs)
        }

        // Запрашиваем все поля для наполнения cache
        _log.Debug("USE cache - get ALL fields from external service: entityName", entity.Name)
        if exists, rowOut, err = s.getExternal(ctx, requestID, entity, options, key, keyArgs...); err != nil {
            return false, nil, err
        }

        // Добавим считанные данные в cache
        if exists && rowOut != nil {

            // TODO - блокировки перенести на уровень выше
            //// Заблокируем объект - теперь его можно использовать на чтение
            //rowOut.RLock()

            // TODO - ответ из функции происходит быстрее, чем реально помещается в cache
            if err = s.cacheSetRowUnsafe(nil, rowOut); err != nil { // кэшируем все кличи
                //rowOut.RUnlock()
                return false, nil, err
                //} else {
                //	_log.Info("START - ADD to cache: requestID, entityName, keyName, keyArgs, object.PtrValue", requestID, entity.Name, key.Name, keyArgs, &rowOut.Value)
            }

            //// Не держать блокировку текущего объекта
            //if !keepRLock {
            //	rowOut.RUnlock()
            //}
        }

        _log.Debug("SUCCESS: requestID, entityName, key, keyArgs, exists, duration", requestID, entity.Name, key.Name, keyArgs, exists, time.Now().Sub(tic))

        return exists, rowOut, nil
    }
    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && options != nil {}", []interface{}{s, entity, options}).PrintfError()
}

// getExternal извлечь данные в struct - только запрошенные поля
func (s *Service) getExternal(ctx context.Context, requestID uint64, entity *_meta.Entity, options *_meta.Options, key *_meta.Key, keyArgs ...interface{}) (exists bool, rowOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entity != nil && options != nil {

        tic := time.Now()

        _log.Debug("START: requestID, entityName, keyName, keyArgs", requestID, entity.Name, key.Name, keyArgs)

        if entity.StorageName == "" {
            return false, nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - empty 'storage_name'", entity.Name))
        }

        strg, err := s.getStorage(entity.StorageName)
        if err != nil {
            return false, nil, err
        }

        if rowOut, err = s.newRowRestrict(requestID, entity, options); err != nil {
            return false, nil, err
        }

        // Запрос во внешний сервис
        exists, err = strg.Get(ctx, requestID, options.Global.TxExternal, rowOut, key, keyArgs...)
        if err != nil {
            return false, nil, err
        }

        // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
        if err = rowOut.SetXmlNameValueFromTag(); err != nil {
            return false, nil, err
        }

        _log.Debug("SUCCESS: requestID, entityName, key, keyArgs, exists, duration", requestID, entity.Name, key.Name, keyArgs, exists, time.Now().Sub(tic))

        return exists, rowOut, nil
    }
    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && options != nil {}", []interface{}{s, entity, options}).PrintfError()
}
