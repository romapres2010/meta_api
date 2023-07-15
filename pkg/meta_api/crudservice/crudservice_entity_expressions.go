package crudservice

import (
    "fmt"
    "time"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _mes "github.com/romapres2010/meta_api/pkg/common/message"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
    _recover "github.com/romapres2010/meta_api/pkg/common/recover"
)

// processFieldsExpressions выполнить расчет полей
func (s *Service) processFieldsExpressions(requestID uint64, entity *_meta.Entity, rowIn *_meta.Object, rowOut *_meta.Object, action _meta.ExprAction, mess *_mes.Messages) (err error) {
    if s != nil && s.storage != nil && entity != nil && rowOut != nil {

        tic := time.Now()
        restrict := len(rowOut.Fields) > 0

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                err = _recover.GetRecoverError(r, requestID, "processFieldsExpressionsPtr", entity.Name)
            }
        }()

        _log.Debug("START: requestID, entityName, action", requestID, entity.Name, action)

        // по всем выражениям, зарегистрированных на полях
        for _, expr := range entity.FieldsExpr {
            if expr.Field != nil {

                // Лишние поля не считаем
                if restrict {
                    if _, ok := rowOut.Fields[expr.Field.Name]; !ok {
                        continue
                    }
                }

                // Только выражения, которые применимы к типу запроса
                if action == _meta.EXPR_ACTION_GET {
                    if !(expr.Action == _meta.EXPR_ACTION_ALL || expr.Action == _meta.EXPR_ACTION_GET || expr.Action == _meta.EXPR_ACTION_INSIDE_GET || expr.Action == _meta.EXPR_ACTION_POST_GET) {
                        continue
                    }
                } else if action == _meta.EXPR_ACTION_PUT {
                    if !(expr.Action == _meta.EXPR_ACTION_ALL || expr.Action == _meta.EXPR_ACTION_PUT) {
                        continue
                    }
                } else if action == _meta.EXPR_ACTION_INSIDE_GET {
                    if !(expr.Action == _meta.EXPR_ACTION_ALL || expr.Action == _meta.EXPR_ACTION_INSIDE_GET) {
                        continue
                    }
                } else if action == _meta.EXPR_ACTION_POST_GET {
                    if !(expr.Action == _meta.EXPR_ACTION_ALL || expr.Action == _meta.EXPR_ACTION_POST_GET) {
                        continue
                    }
                } else {
                    return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - incorrect action type. Allowed only 'PUT', 'GET'", entity.Name)).PrintfError()
                }

                if expr.Type == _meta.EXPR_CALCULATE {
                    // Вычислим поля
                    if output, err := expr.Calculate(requestID, rowOut); err != nil {
                        mess.AddTypedMessageErr(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, err, entity.Name, expr.Field.Name, expr.Name)
                    } else {
                        _log.Debug("Success calculate: entityName, fieldName, action, output", entity.Name, expr.Name, action, output)
                    }
                } else if expr.Type == _meta.EXPR_COPY && rowIn != nil {
                    // Скопируем поля из входной структуры, если ее нет - то не считать ошибкой
                    if output, err := expr.Copy(requestID, rowIn, rowOut); err != nil {
                        mess.AddTypedMessageErr(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, err, entity.Name, expr.Field.Name, expr.Name)
                    } else {
                        _log.Debug("Success copy: entityName, fieldName, action, output", entity.Name, expr.Name, action, output)
                    }
                }
            }
        }

        if mess.HasAnyError() {
            _log.Debug("ERROR: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
        } else {
            _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
        }
        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storage != nil && entity != nil && rowOut != nil {}", []interface{}{s, entity, rowOut}).PrintfError()
}

//
//// processFieldsExpressionsPtr выполнить расчет полей
//func (s *Service) processFieldsExpressionsPtr(requestID uint64, entity *_meta.Entity, outFields _meta.FieldsMap, rowInPtr interface{}, rowOutPtr interface{}, action _meta.ExprAction, mess *_mes.Messages) (err error) {
//	if s != nil && s.storage != nil && entity != nil && rowOutPtr != nil {
//
//		tic := time.Now()
//
//		// Функция восстановления после паники в reflect
//		defer func() {
//			r := recover()
//			if r != nil {
//				err = _recover.GetRecoverError(r, requestID, "processFieldsExpressionsPtr", entity.Name)
//			}
//		}()
//
//		_log.Debug("START: requestID, entityName, action", requestID, entity.Name, action)
//
//		for _, expr := range entity.FieldsExpr {
//			if expr.Field != nil {
//				// Лишние поля не считаем
//				if _, ok := outFields[expr.Field.Name]; !ok {
//					continue
//				}
//
//				// Только выражения, которые применимы к типу запроса
//				if action == _meta.EXPR_ACTION_GET {
//					if !(expr.Action == _meta.EXPR_ACTION_ALL || expr.Action == _meta.EXPR_ACTION_GET) {
//						continue
//					}
//				} else if action == _meta.EXPR_ACTION_PUT {
//					if !(expr.Action == _meta.EXPR_ACTION_ALL || expr.Action == _meta.EXPR_ACTION_PUT) {
//						continue
//					}
//				} else {
//					return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - incorrect action type. Allowed only 'PUT', 'GET'", entity.Name)).PrintfError()
//				}
//
//				if expr.Type == _meta.EXPR_CALCULATE {
//					// Вычислим поля
//					if output, err := expr.CalculatePtr(requestID, reflect.ValueOf(rowOutPtr)); err != nil {
//						mess.AddTypedMessage(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, entity.Name, expr.Field.Name, expr.Name, err.Error())
//					} else {
//						_log.Debug("Success calculate: entityName, fieldName, action, output", entity.Name, expr.Name, action, output)
//					}
//				} else if expr.Type == _meta.EXPR_COPY && rowInPtr != nil {
//					// Скопируем поля из входной структуры, если ее нет - то не считать ошибкой
//					if output, err := expr.CopyPtr(requestID, reflect.ValueOf(rowInPtr), reflect.ValueOf(rowOutPtr)); err != nil {
//						mess.AddTypedMessage(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, entity.Name, expr.Field.Name, expr.Name, err.Error())
//					} else {
//						_log.Debug("Success copy: entityName, fieldName, action, output", entity.Name, expr.Name, action, output)
//					}
//				}
//			}
//		}
//
//		if mess.HasAnyError() {
//			_log.Debug("ERROR: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
//		} else {
//			_log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
//		}
//		return nil
//	}
//	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storage != nil && entity != nil && rowOutPtr != nil {}", []interface{}{s, entity, rowOutPtr}).PrintfError()
//}
