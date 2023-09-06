package apiservice

import (
    "context"
    "fmt"
    _recover "github.com/romapres2010/meta_api/pkg/common/recover"
    "reflect"
    "time"

    _ctx "github.com/romapres2010/meta_api/pkg/common/ctx"
    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
    _metrics "github.com/romapres2010/meta_api/pkg/common/metrics"
)

// SelectMarshal извлечь данные и преобразовать в JSON / XML / YAML / XLS
func (s *Service) SelectMarshal(ctx context.Context, entityName string, inFormat string, queryOptions _meta.QueryOptions) (exists bool, outBuf []byte, outFormat string, err error) {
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

        if exists, outObject, err = s.Select(localCtx, requestID, entity, options, options.CascadeUp, options.CascadeDown, nil); err != nil {
            if outObject == nil { // структуры с встроенной ошибкой нет - возвращаем просто ошибки
                return false, nil, inFormat, err
            }
        }

        // сформируем ответ, возможно с уже встроенной ошибкой
        if outObject != nil {
            var errInner error
            outBuf, errInner = s.marshal(requestID, outObject.Value, "Select", entityName, options.Global.OutFormat)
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

// Select извлечь данные в slice - только запрошенные поля
func (s *Service) Select(ctx context.Context, requestID uint64, entity *_meta.Entity, options *_meta.Options, cascadeUp int, cascadeDown int, key *_meta.Key, keyArgs ...interface{}) (exists bool, rowsOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entity != nil && options != nil {

        tic := time.Now()
        errors := _err.Errors{}

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        // Функция восстановления после паники в reflect
        defer func() {
            if r := recover(); r != nil {
                rowsOut = nil
                err = _recover.GetRecoverError(r, requestID, "Select", entity.Name)
            }
        }()

        // Разрешено ли запрашивать
        if entity.Modify.RetrieveRestrict {
            return false, nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to retrieve", entity.Name))
        }

        // TODO - начать транзакцию на чтение, если txExternalId == 0

        // Найти в cache или считать из внешнего сервиса
        exists, rowsOut, err = s.selectUnsafe(ctx, requestID, entity, options, cascadeUp, cascadeDown, nil)
        if err != nil {
            errors.Append(requestID, err)
        }

        { // Постобработка - каскадная обработка, вычисления, валидация
            if exists {
                if rowsOut != nil {
                    if err = s.processPost(requestID, rowsOut, _meta.EXPR_ACTION_POST_GET, true, true, true); err != nil {
                        errors.Append(requestID, err)
                    }
                } else {
                    // ситуация крайне странная
                    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowsOut != nil {}", []interface{}{rowsOut}).PrintfError()
                }
            }
        } // Постобработка - каскадная обработка, вычисления, валидация

        { // Если в опциях есть динамическая POST фильтрация, то отработаем ее
            if exists {
                if rowsOut != nil {
                    if expr := rowsOut.Options.FilterPostExpr; expr != nil {
                        // Только выражения, которые применимы к типу запроса
                        if expr.CheckAction(_meta.EXPR_ACTION_POST_GET) {
                            if rowsOutFiltering, err := s.processRowsFiltering(requestID, expr, rowsOut); err != nil {
                                return false, nil, err
                            } else {
                                // Переопределим после фильтрации
                                if rowsOutFiltering != nil { // Фильтрация может удалить все строки
                                    rowsOut = rowsOutFiltering
                                } else {
                                    exists = false
                                    rowsOut = nil
                                }
                            }
                        }
                    }
                } else {
                    // ситуация крайне странная
                    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowsOut != nil {}", []interface{}{rowsOut}).PrintfError()
                }
            }
        } // Если в опциях есть динамическая POST фильтрация, то отработаем ее

        _metrics.IncMetaCountVec("Select", entity.Name)
        _metrics.AddMetaDurationVec("Select", entity.Name, time.Now().Sub(tic))
        _metrics.AddMetaDuration(time.Now().Sub(tic))

        if len(errors) > 0 {
            _log.Debug("ERROR: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
            if key != nil {
                return false, nil, errors.Error(requestID, fmt.Sprintf("Entity '%s' Key '%s'['%s']=['%s'] - error select", entity.Name, key.Name, key.FieldsString(), _meta.ArgsToString("','", keyArgs...)))
            } else {
                return false, nil, errors.Error(requestID, fmt.Sprintf("Entity '%s' - error select", entity.Name))
            }
        } else {
            _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
            return exists, rowsOut, nil
        }
    }
    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && options != nil {}", []interface{}{s, entity, options}).PrintfError()
}

// selectUnsafe извлечь данные в slice - только запрошенные поля
func (s *Service) selectUnsafe(ctx context.Context, requestID uint64, entity *_meta.Entity, options *_meta.Options, cascadeUp int, cascadeDown int, key *_meta.Key, keyArgs ...interface{}) (exists bool, rowsOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entity != nil && options != nil {

        tic := time.Now()
        errors := _err.Errors{}

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        // Разрешено ли запрашивать
        if entity.Modify.RetrieveRestrict {
            return false, nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to retrieve", entity.Name))
        }

        { // Извлечь из cache или внешнего источника
            var rowsResult *_meta.Object

            //if useCache {
            //	// TODO - отказаться от использования кэш для массовой выборки?
            //	if rowsResult, err = s.selectCache(ctx, requestID, txExternalId, entity, outFields, queryOptions, keepRLock); err != nil {
            //		errors.Append(requestID, err)
            //	} else {
            //		if rowsResult != nil {
            //
            //			// Сформировать выходную структуру
            //			if rowsOut, err = s.newSliceRestrict(requestID, entity, outFields); err != nil {
            //				errors.Append(requestID, err)
            //			} else {
            //				// Скопируем только те поля, которые нужные в ответе
            //				_log.Debug("Deep CopyField Struct Slice: entityName", entity.Name)
            //				if err = entity.CopyObjectSlice(rowsResult, rowsOut, outFields); err != nil {
            //					errors.Append(requestID, err)
            //				}
            //			}
            //		}
            //	}
            //} else {
            if exists, rowsResult, err = s.selectExternal(ctx, requestID, entity, options, key, keyArgs...); err != nil {
                errors.Append(requestID, err)
            } else {
                rowsOut = rowsResult // копировать структуры не нужно, так как возвращаются только нужные поля
            }
            //}
        } // Извлечь из cache или внешнего источника

        { // После извлечения - вычисления, валидация, без каскадной обработки
            if len(errors) == 0 {
                if exists {
                    if rowsOut != nil {
                        for _, row := range rowsOut.Objects {
                            // TODO - вынести за пределы цикла
                            //mess := _mes.Messages{}
                            //localErrors := _err.Errors{}

                            //if err = s.processGet(ctx, requestID, nil, row, _meta.EXPR_ACTION_POST_FETCH, 0, 0, false, true, &mess, &localErrors); err != nil {
                            if err = s.processGet(ctx, requestID, nil, row, _meta.EXPR_ACTION_POST_FETCH, 0, 0, false, true); err != nil {
                                errors.Append(requestID, err)
                                //return false, nil, err
                                //} else {
                                //    // TODO - вынести за пределы цикла
                                //
                                //    if !options.Global.EmbedError { // Не встраиваем ошибки в тело данных
                                //        errors.AppendErrors(requestID, localErrors)
                                //
                                //        if mess.HasAnyError() {
                                //            mesErrors := mess.GetMessages().Errors(options.Global.OutTrace, 3) // Соберем сообщения в набор ошибок
                                //            errors.AppendErrors(requestID, mesErrors)
                                //        }
                                //    }
                            }
                        }
                    } else {
                        // ситуация крайне странная
                        return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowsOut != nil {}", []interface{}{rowsOut}).PrintfError()
                    }
                }
            }
        } // После извлечения - вычисления, валидация, без каскадной обработки

        { // Если в опциях есть динамическая PRE фильтрация, то отработаем ее
            if exists {
                if rowsOut != nil {
                    if expr := rowsOut.Options.FilterPreExpr; expr != nil {
                        // Только выражения, которые применимы к типу запроса
                        if expr.CheckAction(_meta.EXPR_ACTION_INSIDE_GET) {
                            if rowsOutFiltering, err := s.processRowsFiltering(requestID, expr, rowsOut); err != nil {
                                return false, nil, err
                            } else {
                                // Переопределим после фильтрации
                                if rowsOutFiltering != nil { // Фильтрация может удалить все строки
                                    rowsOut = rowsOutFiltering
                                } else {
                                    exists = false // данных не найдено
                                    rowsOut = nil
                                }
                            }
                        }
                    }
                } else {
                    // ситуация крайне странная
                    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowsOut != nil {}", []interface{}{rowsOut}).PrintfError()
                }
            }
        } // Если в опциях есть динамическая PRE фильтрация, то отработаем ее

        { // Постобработка - каскадная обработка, вычисления, валидация
            if len(errors) == 0 {
                if exists {
                    if rowsOut != nil {
                        for _, rowOut := range rowsOut.Objects {
                            //// TODO - вынести за пределы цикла
                            //mess := _mes.Messages{}
                            //localErrors := _err.Errors{}

                            //if err = s.processGet(ctx, requestID, nil, rowOut, _meta.EXPR_ACTION_INSIDE_GET, cascadeUp, cascadeDown, rowOut.Options.Global.Validate, true, &mess, &localErrors); err != nil {
                            if err = s.processGet(ctx, requestID, nil, rowOut, _meta.EXPR_ACTION_INSIDE_GET, cascadeUp, cascadeDown, rowOut.Options.Global.Validate, true); err != nil {
                                errors.Append(requestID, err)
                                //
                                //    return false, nil, err
                                //} else {
                                //    // TODO - вынести за пределы цикла
                                //
                                //    if !options.Global.EmbedError { // Не встраиваем ошибки в тело данных
                                //        errors.AppendErrors(requestID, localErrors)
                                //
                                //        if mess.HasAnyError() {
                                //            mesErrors := mess.GetMessages().Errors(options.Global.OutTrace, 3) // Соберем сообщения в набор ошибок
                                //            errors.AppendErrors(requestID, mesErrors)
                                //        }
                                //    }
                            }
                        }
                    } else {
                        // ситуация крайне странная
                        return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowsOut != nil {}", []interface{}{rowsOut}).PrintfError()
                    }
                }
            }
        } // Постобработка - каскадная обработка, вычисления, валидация

        if len(errors) > 0 {
            _log.Debug("ERROR: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
            return false, nil, errors.Error(requestID, fmt.Sprintf("Select Entities '%s' - ERROR", entity.Name))
        } else {
            _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
            return exists, rowsOut, nil
        }
    }
    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && options != nil {}", []interface{}{s, entity, options}).PrintfError()
}

// selectCache извлечь данные в slice - все поля
func (s *Service) selectCache(ctx context.Context, requestID uint64, entity *_meta.Entity, processOptions *_meta.Options, key *_meta.Key, keyArgs ...interface{}) (exists bool, rowsOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entity != nil && processOptions != nil {

        tic := time.Now()

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        // Запрашиваем все поля для наполнения cache
        _log.Debug("USE cache - get ALL fields from external service: entityName", entity.Name)
        if exists, rowsOut, err = s.selectExternal(ctx, requestID, entity, processOptions, key, keyArgs...); err != nil {
            return false, nil, err
        }

        //// Добавим считанные данные в cache
        //rowsOutValue := reflect.Indirect(rowsOut.Value)
        //for i := 0; i < rowsOutValue.Len(); i++ {
        //	rowOutPtrValue := rowsOutValue.Index(i).Addr() // указатель на текущую структуру
        //
        //	rowOut := &_meta.Object{
        //		//Key:        rowsIn.Key,
        //		StructType: rowsOut.StructType,
        //		fields:     rowsOut.fields,
        //		Val:        rowOutPtrValue.Interface(),
        //		Value:      rowOutPtrValue,
        //	}
        //
        //	// Заблокируем объект - теперь его можно использовать на чтение
        //	rowOut.RLock()
        //
        //	if err = s.cacheSetRowUnsafe(entity, nil, rowOut); err != nil { // кэшируем все кличи
        //		rowOut.RUnlock()
        //		return nil, err
        //	}
        //
        //	// Не держать блокировку текущего объекта
        //	if !keepRLock {
        //		rowOut.RUnlock()
        //	}
        //}

        _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

        return exists, rowsOut, nil
    }
    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && processOptions != nil {}", []interface{}{s, entity, processOptions}).PrintfError()
}

// selectExternal извлечь данные в slice - только запрошенные поля
func (s *Service) selectExternal(ctx context.Context, requestID uint64, entity *_meta.Entity, processOptions *_meta.Options, key *_meta.Key, keyArgs ...interface{}) (exists bool, rowsOut *_meta.Object, err error) {
    if s != nil && s.storageMap != nil && entity != nil && processOptions != nil {

        tic := time.Now()

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        if entity.StorageName == "" {
            return false, nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - empty 'storage_name'", entity.Name))
        }

        strg, err := s.getStorage(entity.StorageName)
        if err != nil {
            return false, nil, err
        }

        if rowsOut, err = s.newSliceRestrict(requestID, entity, processOptions, 0, 64); err != nil {
            return false, nil, err
        }

        // Запрос во внешний сервис - массив срок с пагинацией
        exists, err = strg.Select(ctx, requestID, processOptions.Global.TxExternal, rowsOut, key, keyArgs...)
        if err != nil {
            return false, nil, err
        }

        if exists {
            if rowsOut != nil {
                rowsOutRV := reflect.Indirect(rowsOut.RV)
                rowsOutRVLen := rowsOutRV.Len()
                for i := 0; i < rowsOutRVLen; i++ {

                    rowOutPtrRV := rowsOutRV.Index(i) // указатель на текущую структуру
                    rowOut := rowsOut.NewFromRV(rowOutPtrRV, false)
                    rowsOut.AppendObject(rowOut)

                }
            } else {
                // ситуация крайне странная
                return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowsOut != nil {}", []interface{}{rowsOut}).PrintfError()
            }
        }

        // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
        if err = rowsOut.SetXmlNameValueFromTagSlice(); err != nil {
            return false, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR set XMLName", entity.Name)).PrintfError()
        }

        _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

        return exists, rowsOut, nil
    }
    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && processOptions != nil {}", []interface{}{s, entity, processOptions}).PrintfError()
}
