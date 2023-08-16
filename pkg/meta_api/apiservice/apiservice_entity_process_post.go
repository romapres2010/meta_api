package apiservice

import (
    "fmt"
    "time"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _mes "github.com/romapres2010/meta_api/pkg/common/message"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
)

// processPost - рекурсивная пост обработка, включая валидацию и вычисление полей
func (s *Service) processPost(requestID uint64, objectIn *_meta.Object, object *_meta.Object, queryOptions _meta.QueryOptions, action _meta.ExprAction, mess *_mes.Messages, errors *_err.Errors) (err error) {
    if s != nil && object != nil && object.Entity != nil && object.Options != nil {

        tic := time.Now()

        _log.Debug("START: requestID, entityName, object.IsSlice", requestID, object.Entity.Name, object.IsSlice)

        if object.IsSlice {

            sliceObject := object // обработка массива - slice

            for _, row := range sliceObject.Objects {
                localErrors := _err.Errors{}
                if err = s.processPost(requestID, nil, row, queryOptions, action, mess, &localErrors); err != nil {
                    errors.Append(requestID, err)
                } else {
                    if !object.Options.EmbedError { // Не встраиваем ошибки в тело данных
                        errors.AppendErrors(requestID, localErrors)
                    }
                }
            }

            // Обработать ошибку - встраивать в slice некуда
            if len(*errors) > 0 || mess.HasAnyError() {
                _log.Debug("ERROR: requestID, entityName, duration, errors", requestID, object.Entity.Name, time.Now().Sub(tic), errors)
                return errors.Error(requestID, fmt.Sprintf("processPost '%s' - ERROR", object.Entity.Name))
            } else {
                _log.Debug("SUCCESS: requestID, entityName, duration", requestID, object.Entity.Name, time.Now().Sub(tic))
                return nil
            }

        } else {

            rowObject := object // обработка одного объекта - struct

            // Вычисляемые поля
            if err = s.processFieldsExpressions(requestID, nil, rowObject, action, mess); err != nil {
                errors.Append(requestID, err)
            }

            // Валидация данных
            if object.Options.Validate && s.validator != nil {
                if err = s.validator.ValidateObject(requestID, rowObject, mess); err != nil {
                    errors.Append(requestID, err)
                }
            }

            // Обработать Association
            for _, associationRow := range rowObject.AssociationMap {
                localErrors := _err.Errors{}
                if err = s.processPost(requestID, nil, associationRow, queryOptions, action, mess, &localErrors); err != nil {
                    errors.Append(requestID, err)
                } else {
                    if !object.Options.EmbedError { // Не встраиваем ошибки в тело данных
                        errors.AppendErrors(requestID, localErrors)
                    }
                }
            }

            // Обработать Composition
            for composition, compositionRows := range rowObject.CompositionMap {
                localErrors := _err.Errors{}
                if err = s.processPost(requestID, nil, compositionRows, queryOptions, action, mess, &localErrors); err != nil {
                    errors.Append(requestID, err)
                } else {
                    if !object.Options.EmbedError { // Не встраиваем ошибки в тело данных
                        errors.AppendErrors(requestID, localErrors)
                    }
                }

                // Выполним статическую фильтрацию, встроенную в Meta
                if object.Options.StaticFiltering {
                    for _, expr := range composition.Exprs {

                        // Только выражения, которые применимы к типу запроса
                        if !expr.CheckAction(action) {
                            continue
                        }

                        // Фильтрация Composition
                        //if compositionRowsOut, err := s.processCompositionFiltering(requestID, expr, rowObject, compositionRows, composition, mess); err != nil {
                        if compositionRowsOut, err := s.processCompositionFiltering(requestID, expr, rowObject, compositionRows, composition); err != nil {
                            errors.Append(requestID, err)
                        } else {
                            if compositionRowsOut != nil {
                                // Переопределим текущую Composition после фильтрации
                                rowObject.CompositionMap[composition] = compositionRowsOut
                            } else {
                                // Пустой набор после фильтрации - удаляем Composition
                                delete(rowObject.CompositionMap, composition)
                            }
                        }
                    }
                }

                // Если в опциях есть динамическая фильтрация, то отработаем ее
                if object.Options.FilterRefExprs != nil {

                    // Если определено выражение для расчета composition - выполним его
                    if expr, ok := object.Options.FilterRefExprs[composition]; ok {

                        // Только выражения, которые применимы к типу запроса
                        if !expr.CheckAction(action) {
                            continue
                        }

                        // Фильтрация Composition
                        //if compositionRowsOut, err := s.processCompositionFiltering(requestID, expr, rowObject, compositionRows, composition, mess); err != nil {
                        if compositionRowsOut, err := s.processCompositionFiltering(requestID, expr, rowObject, compositionRows, composition); err != nil {
                            errors.Append(requestID, err)
                        } else {
                            if compositionRowsOut != nil {
                                // Переопределим текущую Composition после фильтрации
                                rowObject.CompositionMap[composition] = compositionRowsOut
                            } else {
                                // Пустой набор после фильтрации - удаляем Composition
                                delete(rowObject.CompositionMap, composition)
                            }
                        }
                    }
                }
            }

            // Встроить ошибку
            if len(*errors) > 0 || mess.HasAnyError() {
                _log.Debug("ERROR: requestID, entityName, duration, errors", requestID, object.Entity.Name, time.Now().Sub(tic), errors)

                if object.Options.EmbedError { // Встраиваем ошибки в тело данных

                    if mess.HasAnyError() {
                        mesErrors := mess.GetMessages().Errors(object.Options.OutTrace, 3) // Соберем сообщения в набор ошибок
                        errors.AppendErrors(requestID, mesErrors)
                    }

                    if err = rowObject.SetErrorValue(errors); err != nil {
                        return err
                    }
                } else {
                    return errors.Error(requestID, fmt.Sprintf("processPost '%s' - ERROR", object.Entity.Name))
                }
            } else {
                _log.Debug("SUCCESS: requestID, entityName, duration", requestID, object.Entity.Name, time.Now().Sub(tic))
            }
        }

        return nil
    } else {
        return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && object != nil && object.Entity != nil && object.Options != nil {}", []interface{}{s, object}).PrintfError()
    }
}
