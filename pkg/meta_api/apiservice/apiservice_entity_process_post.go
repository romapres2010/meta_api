package apiservice

import (
    "context"
    "fmt"
    "time"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
)

// processPost - рекурсивная пост обработка, включая валидацию и вычисление полей
func (s *Service) processPost(ctx context.Context, requestID uint64, objectOut *_meta.Object, action _meta.ExprAction, validate bool, calculate bool, filter bool, checkExists bool, checkNotExists bool) (err error) {
    if s != nil && objectOut != nil && objectOut.Entity != nil && objectOut.Options != nil {

        tic := time.Now()
        errors := _err.Errors{}

        _log.Debug("START: requestID, entityName, objectOut.IsSlice", requestID, objectOut.Entity.Name, objectOut.IsSlice)

        if objectOut.IsSlice {

            rowsOut := objectOut // обработка массива - slice

            for _, rowOut := range rowsOut.Objects {
                if err = s.processPost(ctx, requestID, rowOut, action, validate, calculate, filter, checkExists, checkNotExists); err != nil {
                    errors.Append(requestID, err)
                }
            }

            // Обработать ошибку - встраивать в slice некуда
            if len(errors) > 0 {
                _log.Debug("ERROR: requestID, entityName, duration, errors", requestID, objectOut.Entity.Name, time.Now().Sub(tic), errors)
                return errors.Error(requestID, fmt.Sprintf("Entity '%s' Slice - post process error", objectOut.Entity.Name))
            } else {
                _log.Debug("SUCCESS: requestID, entityName, duration", requestID, objectOut.Entity.Name, time.Now().Sub(tic))
                return nil
            }

        } else {

            rowOut := objectOut // обработка одного объекта - struct

            // Обработать Association
            for _, associationRow := range rowOut.AssociationMap {
                //localErrors := _err.Errors{}
                if err = s.processPost(ctx, requestID, associationRow, action, validate, calculate, filter, false, false); err != nil {
                    errors.Append(requestID, err)
                    //} else {
                    //    if !objectOut.Options.Global.EmbedError { // Не встраиваем ошибки в тело данных
                    //        errors.AppendErrors(requestID, localErrors)
                    //    }
                }
            }

            // Обработать Composition
            for composition, compositionRows := range rowOut.CompositionMap {
                //localErrors := _err.Errors{}
                if err = s.processPost(ctx, requestID, compositionRows, action, validate, calculate, filter, checkExists, checkNotExists); err != nil {
                    errors.Append(requestID, err)
                    //} else {
                    //    if !objectOut.Options.Global.EmbedError { // Не встраиваем ошибки в тело данных
                    //        errors.AppendErrors(requestID, localErrors)
                    //    }
                }

                if filter {
                    // Выполним статическую фильтрацию, встроенную в Meta
                    if objectOut.Options.Global.StaticFiltering {
                        for _, expr := range composition.Exprs {

                            // Только выражения, которые применимы к типу запроса
                            if !expr.CheckAction(action) {
                                continue
                            }

                            // Фильтрация Composition
                            if compositionRowsOut, err := s.processCompositionFiltering(requestID, expr, rowOut, compositionRows, composition); err != nil {
                                errors.Append(requestID, err)
                            } else {
                                if compositionRowsOut != nil {
                                    // Переопределим текущую Composition после фильтрации
                                    rowOut.CompositionMap[composition] = compositionRowsOut
                                } else {
                                    // Пустой набор после фильтрации - удаляем Composition
                                    delete(rowOut.CompositionMap, composition)
                                }
                            }
                        }
                    }

                    // Если в опциях есть динамическая фильтрация, то отработаем ее
                    if objectOut.Options.FilterPostRefExprs != nil {

                        // Если определено выражение для расчета composition - выполним его
                        if expr, ok := objectOut.Options.FilterPostRefExprs[composition]; ok {

                            // Только выражения, которые применимы к типу запроса
                            if !expr.CheckAction(action) {
                                continue
                            }

                            // Фильтрация Composition
                            if compositionRowsOut, err := s.processCompositionFiltering(requestID, expr, rowOut, compositionRows, composition); err != nil {
                                errors.Append(requestID, err)
                            } else {
                                if compositionRowsOut != nil {
                                    // Переопределим текущую Composition после фильтрации
                                    rowOut.CompositionMap[composition] = compositionRowsOut
                                } else {
                                    // Пустой набор после фильтрации - удаляем Composition
                                    delete(rowOut.CompositionMap, composition)
                                }
                            }
                        }
                    }
                }
            }

            // Вычисляемые поля
            if calculate {
                if !rowOut.Options.Global.SkipCalculation {
                    if err = s.processFieldsExpressions(requestID, nil, rowOut, action); err != nil {
                        errors.Append(requestID, err)
                    }
                }
            }

            // Валидация данных
            if validate {
                if rowOut.Options.Global.Validate && s.validator != nil {
                    if err = s.validator.ValidateObject(requestID, rowOut); err != nil {
                        errors.Append(requestID, err)
                    }
                }
            }

            { // Проверка ключей PK, UK - дубль по ключу
                if checkExists || checkNotExists {
                    for _, key := range rowOut.Entity.Keys {
                        if key != nil && (key.Type == _meta.KEY_TYPE_PK || key.Type == _meta.KEY_TYPE_UK) {
                            exists, _, _, err := s.getByKeyUnsafe(ctx, requestID, rowOut.Entity, rowOut.Options, rowOut, key)
                            if err != nil {
                                errors.Append(requestID, err)
                            } else {
                                if exists {
                                    // Найден дубль по ключу
                                    if checkExists {
                                        errors.Append(requestID, _err.NewTypedTraceEmpty(_err.ERR_API_DUPLICATE_VALUE_ON_KEY, requestID, rowOut.Entity.Name, rowOut.KeyValueString(key)))
                                    }
                                } else {
                                    // Не найден по ключу
                                    if checkNotExists {
                                        errors.Append(requestID, _err.NewTypedTraceEmpty(_err.ERR_API_NO_DATA_FOUND_ON_KEY, requestID, rowOut.Entity.Name, rowOut.KeyValueString(key)))
                                    }
                                }
                            }
                        }
                    }
                }
            } // Проверка ключей PK, UK - дубль по ключу

            _log.Debug("END: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), len(errors))
            _, err = s.processErrors(requestID, rowOut, errors, rowOut.Options.Global.EmbedError, "Post process")
            return err
            //
            //// Встроить ошибку
            //if len(errors) > 0 {
            //    _log.Debug("ERROR: requestID, entityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), errors)
            //
            //    if rowOut.Options.Global.EmbedError { // Встраиваем ошибки в тело данных
            //        if err = rowOut.SetErrorValue(errors); err != nil {
            //            errors.Append(requestID, err)
            //            return errors.Error(requestID, fmt.Sprintf("Entity '%s' - SetErrorValue error", objectOut.Entity.Name))
            //        }
            //    } else {
            //        return errors.Error(requestID, fmt.Sprintf("Entity '%s', Keys [%s] - post process error", objectOut.Entity.Name, objectOut.KeysValueString()))
            //    }
            //} else {
            //    _log.Debug("SUCCESS: requestID, entityName, duration", requestID, objectOut.Entity.Name, time.Now().Sub(tic))
            //}
        }
        //return nil

    } else {
        return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && objectOut != nil && objectOut.Entity != nil && objectOut.Options != nil {}", []interface{}{s, objectOut}).PrintfError()
    }
}
