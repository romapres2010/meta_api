package apiservice

import (
	"fmt"
	"reflect"
	"time"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	_mes "github.com/romapres2010/meta_api/pkg/common/message"
	_meta "github.com/romapres2010/meta_api/pkg/common/meta"
	_recover "github.com/romapres2010/meta_api/pkg/common/recover"
)

// processFieldsExpressions выполнить расчет полей
func (s *Service) processFieldsExpressions(requestID uint64, entity *_meta.Entity, rowIn *_meta.Object, row *_meta.Object, action _meta.ExprAction, mess *_mes.Messages) (err error) {
	if s != nil && s.storageMap != nil && entity != nil && row != nil && entity == row.Entity {

		tic := time.Now()
		restrict := len(row.Fields) > 0

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, requestID, "processFieldsExpressionsPtr", entity.Name)
			}
		}()

		_log.Debug("START: requestID, entityName, action", requestID, entity.Name, action)

		// по всем выражениям, зарегистрированных на полях
		for _, expr := range entity.FieldsExpr() {
			if expr.Field() != nil {

				// Лишние поля не считаем
				if restrict {
					if _, ok := row.Fields[expr.Field().Name]; !ok {
						continue
					}
				}

				// Только выражения, которые применимы к типу запроса
				if !expr.CheckAction(action) {
					continue
				}

				if expr.Type == _meta.EXPR_CALCULATE {
					// Вычислим поля
					if output, err := expr.CalculateField(requestID, row); err != nil {
						mess.AddTypedMessageErr(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, err, entity.Name, expr.Field().Name, expr.Name)
					} else {
						_log.Debug("Success calculate: entityName, exprName, action, output", entity.Name, expr.Name, action, output)
					}
				} else if expr.Type == _meta.EXPR_COPY && rowIn != nil {
					// Скопируем поля из входной структуры, если ее нет - то не считать ошибкой
					if output, err := expr.CopyField(requestID, rowIn, row); err != nil {
						mess.AddTypedMessageErr(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, err, entity.Name, expr.Field().Name, expr.Name)
					} else {
						_log.Debug("Success copy: entityName, exprName, action, output", entity.Name, expr.Name, action, output)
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
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && row != nil && entity == row.Entity {}", []interface{}{s, entity, row}).PrintfError()
}

// processCompositionFiltering - отфильтровать composition и вернуть новую composition
func (s *Service) processCompositionFiltering(requestID uint64, entity *_meta.Entity, processOptions *_meta.Options, expr *_meta.Expr, rowIn *_meta.Object, row *_meta.Object, compositionRowsIn *_meta.Object, composition *_meta.Reference, action _meta.ExprAction, mess *_mes.Messages) (compositionRowsOut *_meta.Object, err error) {
	if s != nil && s.storageMap != nil && entity != nil && row != nil && compositionRowsIn != nil && compositionRowsIn.IsSlice && entity == row.Entity && composition != nil {

		tic := time.Now()

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, requestID, "processFieldsExpressionsPtr", entity.Name)
			}
		}()

		_log.Debug("START: requestID, entityName, action", requestID, entity.Name, action)

		//// по всем выражениям, зарегистрированных на полях
		//for _, expr := range composition.Exprs {

		//// Только выражения, которые применимы к типу запроса
		//if !expr.CheckAction(action) {
		//	continue
		//}

		if expr.Type == _meta.EXPR_FILTER {

			// должно быть поле - composition, которое фильтруем
			compositionField := expr.Field()
			if compositionField == nil {
				return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if expr.Field() == nil {}", []interface{}{expr}).PrintfError()
			}

			// Выполним фильтрацию Composition
			if filteredRows, err := expr.Filter(requestID, row); err != nil {
				mess.AddTypedMessageErr(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, err, entity.Name, "", expr.Name)
			} else {
				//_log.Debug("Success filter: entityName, exprName, action, filteredRows", entity.Name, expr.Name, action, filteredRows)
				_log.Debug("Success filter: entityName, exprName, action", entity.Name, expr.Name, action)

				if filteredRows != nil {

					// Создадим новый compositionRowsOut под тот же тип данных и набор полей
					compositionRowsOut, err = s.newSliceRestrict(requestID, compositionRowsIn.Entity, compositionRowsIn.Fields, processOptions)
					if err != nil {
						return nil, err
					}

					// Отфильтрованные строки, из которого будем считывать данные
					filteredRowsRV := reflect.ValueOf(filteredRows)

					// Собственно compositionRowsIn, в который будем вставлять
					compositionRowsOutRV := reflect.Indirect(compositionRowsOut.ReflectValue)

					// Обработаем все строки в отфильтрованном наборе
					for i := 0; i < filteredRowsRV.Len(); i++ {
						filteredRow := filteredRowsRV.Index(i).Interface()                                // Получаем одну структуру в виде interface{}
						filteredRowRV := reflect.ValueOf(filteredRow)                                     // указатель на текущий элемент массива
						compositionRowOut := compositionRowsOut.NewFromReflectValue(filteredRowRV, false) // Новый объект как копия из RF
						compositionRowsOut.AppendObject(compositionRowOut)
						compositionRowsOutRV.Set(reflect.Append(compositionRowsOutRV, reflect.Indirect(compositionRowOut.ReflectValue))) // добавляем в compositionRowsIn структуру
					}

					// Найдем значение поля, в которое поместить новый отфильтрованный slice
					compositionFieldRV, err := row.FieldReflectValue(compositionField)
					if err != nil {
						return nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Composition field='%s' value by in index", entity.Name, compositionField.Name))
					}

					// Если типы можно присваивать
					if reflect.TypeOf(compositionRowsOut.PtrValue).AssignableTo(compositionField.ReflectType()) {
						compositionFieldRV.Set(reflect.ValueOf(compositionRowsOut.PtrValue)) // Встроим указатель на compositionRowsOut в структуру
					} else {
						return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' incompatible Struct type CompositionField='%s' CompositionFieldType='%s', compositionRowsType='%s'", entity.Name, compositionField.Name, compositionField.ReflectType().String(), reflect.TypeOf(compositionRowsOut.PtrValue).String())).PrintfError()
					}
				}
			}
			//}
		}

		if mess.HasAnyError() {
			_log.Debug("ERROR: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
		} else {
			_log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
		}
		return compositionRowsOut, nil
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && row != nil && compositionRowsIn != nil && compositionRowsIn.IsSlice && entity == row.Entity && composition != nil {}", []interface{}{s, entity, row, compositionRowsIn, composition}).PrintfError()
}

// processEntityExpressions выполнить расчеты
func (s *Service) processEntityExpressions(requestID uint64, entity *_meta.Entity, rowIn *_meta.Object, row *_meta.Object, action _meta.ExprAction, mess *_mes.Messages) (err error) {
	if s != nil && s.storageMap != nil && entity != nil && row != nil && entity == row.Entity {

		tic := time.Now()

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, requestID, "processFieldsExpressionsPtr", entity.Name)
			}
		}()

		_log.Debug("START: requestID, entityName, action", requestID, entity.Name, action)

		// по всем выражениям, зарегистрированных на полях
		for _, expr := range entity.Exprs {

			// Только выражения, которые применимы к типу запроса
			if !expr.CheckAction(action) {
				continue
			}

			if expr.Type == _meta.EXPR_FILTER {
				// Вычислим
				if output, err := expr.Filter(requestID, row); err != nil {
					mess.AddTypedMessageErr(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, err, entity.Name, "", expr.Name)
				} else {
					_log.Debug("Success filter: entityName, exprName, action, output", entity.Name, expr.Name, action, output)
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
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && row != nil && entity == row.Entity {}", []interface{}{s, entity, row}).PrintfError()
}

//
//// processFieldsExpressionsPtr выполнить расчет полей
//func (s *Service) processFieldsExpressionsPtr(requestID uint64, entity *_meta.Entity, outFields _meta.fieldsMap, rowInPtr interface{}, rowOutPtr interface{}, action _meta.ExprAction, mess *_mes.Messages) (err error) {
//	if s != nil && s.storageMap != nil && entity != nil && rowOutPtr != nil {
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
//		for _, expr := range entity.fieldsExpr {
//			if expr.field != nil {
//				// Лишние поля не считаем
//				if _, ok := outFields[expr.field.Name]; !ok {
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
//						mess.AddTypedMessage(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, entity.Name, expr.field.Name, expr.Name, err.Error())
//					} else {
//						_log.Debug("Success calculate: entityName, fieldName, action, output", entity.Name, expr.Name, action, output)
//					}
//				} else if expr.Type == _meta.EXPR_COPY && rowInPtr != nil {
//					// Скопируем поля из входной структуры, если ее нет - то не считать ошибкой
//					if output, err := expr.CopyPtr(requestID, reflect.ValueOf(rowInPtr), reflect.ValueOf(rowOutPtr)); err != nil {
//						mess.AddTypedMessage(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, entity.Name, expr.field.Name, expr.Name, err.Error())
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
//	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && rowOutPtr != nil {}", []interface{}{s, entity, rowOutPtr}).PrintfError()
//}
