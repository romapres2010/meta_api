package crudservice

import (
    "context"
    "fmt"
    "reflect"
    "time"

    _ctx "github.com/romapres2010/meta_api/pkg/common/ctx"
    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _mes "github.com/romapres2010/meta_api/pkg/common/message"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"

    storage "github.com/romapres2010/meta_api/pkg/meta_api/storageservice"
)

// SelectMarshal извлечь данные и преобразовать в JSON / XML / YAML / XLS
func (s *Service) SelectMarshal(ctx context.Context, entityName string, inFormat string, queryOptions storage.QueryOptions) (exists bool, outBuf []byte, outFormat string, err error) {
    requestID := _ctx.FromContextHTTPRequestID(ctx) // RequestID передается через context

    if s != nil && s.storage != nil && entityName != "" {

        var options *Options
        var outObject *_meta.Object
        keepRLock := false

        tic := time.Now()

        _log.Debug("START: requestID, entityName", requestID, entityName)

        // Meta может меняться в online - повесим запрет на чтение
        s.metaRLock()
        defer s.metaRUnLock()

        if options, err = s.parseQueryOptions(ctx, requestID, entityName, inFormat, queryOptions); err != nil {
            return false, nil, inFormat, err
        }

        // Разрешено ли запрашивать
        if options.Entity.Modify.RetrieveRestrict {
            return false, nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to retrieve", options.Entity.Name)).PrintfError()
        }

        //if exists, outObject, err = s.selectUnsafe(ctx, requestID, options.TxExternalId, options.Entity, options.Fields, queryOptions, options.UseCache, options.EmbedError, options.Validate, options.OutTrace, keepRLock, options.CascadeUp, options.CascadeDown, nil); err != nil {
        if exists, outObject, err = s.Select(ctx, requestID, options.TxExternalId, options.Entity, options.Fields, queryOptions, options.UseCache, options.EmbedError, options.Validate, options.OutTrace, keepRLock, options.CascadeUp, options.CascadeDown, nil); err != nil {
            if outObject == nil { // структуры с встроенной ошибкой нет - возвращаем просто ошибки
                return false, nil, inFormat, err
            }
        }

        // сформируем ответ, возможно с уже встроенной ошибкой
        if outObject != nil {
            var errInner error
            outBuf, errInner = s.marshal(requestID, outObject.Value, "Select:"+entityName, options.OutFormat)
            if errInner != nil {
                _log.Debug("ERROR - marshal: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
                return false, nil, inFormat, errInner
            } else {
                if exists {
                    _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
                    return true, outBuf, options.OutFormat, nil
                } else {
                    _log.Debug("ERROR EMBEDDED: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
                    return false, outBuf, options.OutFormat, err
                }
            }
        } else {
            _log.Debug("ERROR: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
            return false, nil, inFormat, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - empty rowOutPtr", entityName))
        }

    }
    return false, nil, inFormat, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storage != nil && entityName != '' {}", []interface{}{s, entityName}).PrintfError()
}

// Select извлечь данные в slice - только запрошенные поля
func (s *Service) Select(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, outFields _meta.FieldsMap, queryOptions storage.QueryOptions, useCache bool, embedError bool, validate bool, outTrace bool, keepRLock bool, cascadeUp int, cascadeDown int, key *_meta.Key, keyArgs ...interface{}) (exists bool, rowsOut *_meta.Object, err error) {
    if s != nil && s.storage != nil && entity != nil {

        tic := time.Now()
        errors := _err.Errors{}

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        // Разрешено ли запрашивать
        if entity.Modify.RetrieveRestrict {
            return false, nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to retrieve", entity.Name))
        }

        // TODO - начать транзакцию на чтение, если txExternalId == 0

        // Найти в cache или считать из внешнего сервиса
        exists, rowsOut, err = s.selectUnsafe(ctx, requestID, txExternalId, entity, outFields, queryOptions, useCache, embedError, validate, outTrace, keepRLock, cascadeUp, cascadeDown, nil)
        if err != nil {
            return false, nil, err
        }

        { // Постобработка - каскадная обработка, вычисления, валидация
            if exists {
                if rowsOut != nil {
                    mess := _mes.Messages{}
                    localErrors := _err.Errors{}

                    if err = s.processPost(requestID, entity, nil, rowsOut, embedError, validate, outTrace, _meta.EXPR_ACTION_POST_GET, &mess, &localErrors); err != nil {
                        return false, nil, err
                    } else {
                        if !embedError { // Не встраиваем ошибки в тело данных
                            errors.AppendErrors(requestID, localErrors)

                            if mess.HasAnyError() {
                                mesErrors := mess.GetMessages().Errors(outTrace, 3) // Соберем сообщения в набор ошибок
                                errors.AppendErrors(requestID, mesErrors)
                            }
                        }
                    }
                } else {
                    // ситуация крайне странная
                    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowsOut != nil {}", []interface{}{rowsOut}).PrintfError()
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
    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storage != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}

// Select извлечь данные в slice - только запрошенные поля
func (s *Service) selectUnsafe(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, outFields _meta.FieldsMap, queryOptions storage.QueryOptions, useCache bool, embedError bool, validate bool, outTrace bool, keepRLock bool, cascadeUp int, cascadeDown int, key *_meta.Key, keyArgs ...interface{}) (exists bool, rowsOut *_meta.Object, err error) {
    if s != nil && s.storage != nil && entity != nil {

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
            //				_log.Debug("Deep Copy Struct Slice: entityName", entity.Name)
            //				if err = entity.CopySliceByFieldName(rowsResult, rowsOut, outFields); err != nil {
            //					errors.Append(requestID, err)
            //				}
            //			}
            //		}
            //	}
            //} else {
            if exists, rowsResult, err = s.selectExternal(ctx, requestID, txExternalId, entity, outFields, queryOptions, key, keyArgs...); err != nil {
                errors.Append(requestID, err)
            } else {
                rowsOut = rowsResult // копировать структуры не нужно, так как возвращаются только нужные поля
            }
            //}
        } // Извлечь из cache или внешнего источника

        { // Постобработка - каскадная обработка, вычисления, валидация
            if len(errors) == 0 {
                if exists {
                    if rowsOut != nil {
                        for _, row := range rowsOut.Objects {
                            mess := _mes.Messages{}
                            localErrors := _err.Errors{}

                            if err = s.processGet(ctx, requestID, txExternalId, entity, nil, row, queryOptions, useCache, embedError, validate, outTrace, keepRLock, _meta.EXPR_ACTION_INSIDE_GET, cascadeUp, cascadeDown, &mess, &localErrors); err != nil {
                                return false, nil, err
                            } else {
                                if !embedError { // Не встраиваем ошибки в тело данных
                                    errors.AppendErrors(requestID, localErrors)

                                    if mess.HasAnyError() {
                                        mesErrors := mess.GetMessages().Errors(outTrace, 3) // Соберем сообщения в набор ошибок
                                        errors.AppendErrors(requestID, mesErrors)
                                    }
                                }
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
    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storage != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}

// selectCache извлечь данные в slice - все поля
func (s *Service) selectCache(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, outFields _meta.FieldsMap, queryOptions storage.QueryOptions, keepRLock bool, key *_meta.Key, keyArgs ...interface{}) (exists bool, rowsOut *_meta.Object, err error) {
    if s != nil && s.storage != nil && entity != nil {

        tic := time.Now()

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        // Запрашиваем все поля для наполнения cache
        _log.Debug("USE cache - get ALL fields from external service: entityName", entity.Name)
        if exists, rowsOut, err = s.selectExternal(ctx, requestID, txExternalId, entity, nil, queryOptions, key, keyArgs...); err != nil {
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
    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storage != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}

// selectExternal извлечь данные в slice - только запрошенные поля
func (s *Service) selectExternal(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, outFields _meta.FieldsMap, queryOptions storage.QueryOptions, key *_meta.Key, keyArgs ...interface{}) (exists bool, rowsOut *_meta.Object, err error) {
    if s != nil && s.storage != nil && entity != nil {

        tic := time.Now()

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        if rowsOut, err = s.newSliceRestrict(requestID, entity, outFields); err != nil {
            return false, nil, err
        }

        // Запрос во внешний сервис - массив срок с пагинацией
        exists, err = s.storage.Select(ctx, requestID, txExternalId, rowsOut, queryOptions, key, keyArgs...)
        if err != nil {
            return false, nil, err
        }

        if exists {
            if rowsOut != nil {
                rowsOutValue := reflect.Indirect(rowsOut.ReflectValue)
                for i := 0; i < rowsOutValue.Len(); i++ {
                    rowOutPtrValue := rowsOutValue.Index(i).Addr() // указатель на текущую структуру
                    rowOut := rowsOut.NewFromReflectValue(rowOutPtrValue, false)
                    rowsOut.AppendObject(rowOut)
                }
            } else {
                // ситуация крайне странная
                return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowsOut != nil {}", []interface{}{rowsOut}).PrintfError()
            }
        }

        // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
        if err = entity.SetXmlNameValueFromTagSlice(rowsOut); err != nil {
            return false, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR set XMLName", entity.Name)).PrintfError()
        }

        _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

        return exists, rowsOut, nil
    }
    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storage != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}
