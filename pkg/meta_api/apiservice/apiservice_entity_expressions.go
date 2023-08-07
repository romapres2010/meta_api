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
func (s *Service) processFieldsExpressions(requestID uint64, rowIn *_meta.Object, row *_meta.Object, action _meta.ExprAction, mess *_mes.Messages) (err error) {
	if s != nil && row != nil && row.Entity != nil {

		tic := time.Now()
		restrict := len(row.Fields) > 0

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, requestID, "processFieldsExpressionsPtr", row.Entity.Name)
			}
		}()

		_log.Debug("START: requestID, entityName, action", requestID, row.Entity.Name, action)

		// по всем выражениям, зарегистрированных на полях
		for _, expr := range row.Entity.FieldsExpr() {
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
						mess.AddTypedMessageErr(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, err, row.Entity.Name, expr.Field().Name, expr.Name)
					} else {
						_log.Debug("Success calculate: entityName, exprName, action, output", row.Entity.Name, expr.Name, action, output)
					}
				} else if expr.Type == _meta.EXPR_COPY && rowIn != nil {
					// Скопируем поля из входной структуры, если ее нет - то не считать ошибкой
					if output, err := expr.CopyField(requestID, rowIn, row); err != nil {
						mess.AddTypedMessageErr(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, err, row.Entity.Name, expr.Field().Name, expr.Name)
					} else {
						_log.Debug("Success copy: entityName, exprName, action, output", row.Entity.Name, expr.Name, action, output)
					}
				}
			}
		}

		if mess.HasAnyError() {
			_log.Debug("ERROR: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
		} else {
			_log.Debug("SUCCESS: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
		}
		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && row != nil && row.Entity != nil {}", []interface{}{s, row}).PrintfError()
}

// processCompositionFiltering - отфильтровать composition и вернуть новую composition
func (s *Service) processCompositionFiltering(requestID uint64, expr *_meta.Expr, row *_meta.Object, compositionRowsIn *_meta.Object, composition *_meta.Reference, mess *_mes.Messages) (rowsOut *_meta.Object, err error) {
	if s != nil && row != nil && row.Entity != nil && compositionRowsIn != nil && compositionRowsIn.IsSlice && composition != nil {

		tic := time.Now()

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, requestID, "processCompositionFiltering", row.Entity.Name)
			}
		}()

		_log.Debug("START: requestID, entityName", requestID, row.Entity.Name)

		if expr.Type == _meta.EXPR_FILTER {

			// должно быть поле - composition, которое фильтруем
			compositionField := expr.Field()
			if compositionField == nil {
				return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if expr.Field() == nil {}", []interface{}{expr}).PrintfError()
			}

			// Выполним фильтрацию Composition
			if filteredRows, err := expr.FilterStruct(requestID, row); err != nil {
				// TODO - пересмотреть возврат ошибок - см processEntityFiltering
				mess.AddTypedMessageErr(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, err, row.Entity.Name, "", expr.Name)
			} else {
				//_log.Debug("Success filter: entityName, exprName, action, filteredRows", row.Entity.Name, expr.Name, action, filteredRows)
				_log.Debug("Success filter: entityName, exprName", row.Entity.Name, expr.Name)

				if filteredRows != nil {

					// Отфильтрованные строки, из которого будем считывать данные
					filteredRowsRV := reflect.ValueOf(filteredRows)

					// Количество отфильтрованных строк больше 0
					if filteredRowsRVLen := filteredRowsRV.Len(); filteredRowsRVLen > 0 {

						if rowsOut, err = s.constructFilteredSlice(requestID, filteredRows, compositionRowsIn); err != nil {
							return nil, err
						}

						//// Создадим новый rowsOut под тот же тип данных и набор полей
						//rowsOut, err = s.newSliceRestrict(requestID, compositionRowsIn.Entity, compositionRowsIn.Fields, row.Options)
						//if err != nil {
						//	return nil, err
						//}
						//rowsOut.CopyAssociationFrom(compositionRowsIn) // Скопировать все Association
						//rowsOut.CopyCompositionFrom(compositionRowsIn) // Скопировать все Composition
						//
						//// Собственно rowsOut, в который будем вставлять
						//rowsOutRV := reflect.Indirect(rowsOut.RV)
						//
						//// Обработаем все строки в отфильтрованном []interface{}
						//for i := 0; i < filteredRowsRVLen; i++ {
						//	filteredRow := filteredRowsRV.Index(i).Interface() // Получаем одну структуру в виде interface{}
						//	filteredRowRV := reflect.ValueOf(filteredRow)      // Текущий элемент массива в виде []struct
						//
						//	// Если фильтрация вернула ту же структуру, то можем взять ее напрямую
						//	if filteredRowRV.CanConvert(rowsOut.StructType) {
						//		rowsOutRV.Set(reflect.Append(rowsOutRV, filteredRowRV)) // добавляем []struct в slice rowsOut
						//	} else {
						//		return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' filtering CompositionField='%s' - incompatible Struct type CompositionType='%s', FilteringType='%s'", row.Entity.Name, compositionField.Name, rowsOut.StructType.String(), reflect.TypeOf(filteredRow).String())).PrintfError()
						//	}
						//}
						//
						//// Второй проход по наполненному массиву для формирования объектов
						//rowsOutRVLen := rowsOutRV.Len()
						//for i := 0; i < rowsOutRVLen; i++ {
						//	rowOutPtrRV := rowsOutRV.Index(i).Addr() // указатель на текущую структуру
						//	rowOut := rowsOut.NewFromRV(rowOutPtrRV, false)
						//	rowsOut.AppendObject(rowOut)
						//}

						// Найдем значение поля, в которое поместить новый отфильтрованный slice
						compositionFieldRV, err := row.FieldReflectValue(compositionField)
						if err != nil {
							return nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Composition field='%s' value by in index", row.Entity.Name, compositionField.Name))
						}

						// Если типы можно присваивать
						if reflect.TypeOf(rowsOut.PtrValue).AssignableTo(compositionField.ReflectType()) {
							compositionFieldRV.Set(reflect.ValueOf(rowsOut.PtrValue)) // Встроим указатель на rowsOut в структуру
						} else {
							return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' filtering CompositionField='%s' - incompatible Struct type  CompositionType='%s', compositionRowsType='%s'", row.Entity.Name, compositionField.Name, compositionField.ReflectType().String(), reflect.TypeOf(rowsOut.PtrValue).String())).PrintfError()
						}

						_log.Info("SUCCESS FILTERING: requestID, entityName, inRows, filteredRows, duration", requestID, row.Entity.Name, len(row.Objects), filteredRowsRVLen, time.Now().Sub(tic))
						return rowsOut, nil

					} else {
						// Пустой набор после фильтрации

						// Найдем значение поля, в которое поместить новый отфильтрованный slice
						compositionFieldRV, err := row.FieldReflectValue(compositionField)
						if err != nil {
							return nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Composition field='%s' value by in index", row.Entity.Name, compositionField.Name))
						}

						compositionFieldRV.Set(reflect.Zero(_meta.FIELD_TYPE_COMPOSITION_RT)) // Встроим пустой *interface{}

						_log.Info("EMPTY FILTERING: requestID, entityName, inRows, filteredRows, duration", requestID, row.Entity.Name, len(row.Objects), 0, time.Now().Sub(tic))
						return nil, nil
					}
				}
			}
		}

		if mess.HasAnyError() {
			_log.Debug("ERROR: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
		} else {
			_log.Debug("SUCCESS: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
		}
		return rowsOut, nil
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil  && row != nil && row.Entity != nil && compositionRowsIn != nil && compositionRowsIn.IsSlice && composition != nil {}", []interface{}{s, row, compositionRowsIn, composition}).PrintfError()
}

// processEntityFiltering - отфильтровать и вернуть новый набор строк
func (s *Service) processEntityFiltering(requestID uint64, expr *_meta.Expr, rows *_meta.Object) (rowsOut *_meta.Object, err error) {
	if s != nil && rows != nil && rows.Entity != nil {

		tic := time.Now()

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, requestID, "processEntityFiltering", rows.Entity.Name)
			}
		}()

		_log.Debug("START: requestID, entityName", requestID, rows.Entity.Name)

		if expr.Type == _meta.EXPR_FILTER {

			// Выполним фильтрацию
			if filteredRows, err := expr.FilterSlice(requestID, rows); err != nil {
				return nil, err
			} else {
				_log.Debug("Success filter: entityName, exprName, action", rows.Entity.Name, expr.Name)

				if filteredRows != nil {
					if rowsOut, err = s.constructFilteredSlice(requestID, filteredRows, rows); err != nil {
						return nil, err
					}
					_log.Info("SUCCESS: requestID, entityName, duration", requestID, rows.Entity.Name, time.Now().Sub(tic))
					return rowsOut, nil
				}

				//// TODO - вынести общую часть
				//if filteredRows != nil {
				//	// Отфильтрованные строки, из которого будем считывать данные []interface{}
				//	filteredRowsRV := reflect.ValueOf(filteredRows)
				//
				//	// Количество отфильтрованных строк больше 0
				//	if filteredRowsRVLen := filteredRowsRV.Len(); filteredRowsRVLen > 0 {
				//
				//		// Создадим новый rowsOut под тот же тип данных и набор полей
				//		rowsOut, err = s.newSliceRestrict(requestID, rows.Entity, rows.Fields, rows.Options)
				//		if err != nil {
				//			return nil, err
				//		}
				//		rowsOut.CopyAssociationFrom(rows) // Скопировать все Association
				//		rowsOut.CopyCompositionFrom(rows) // Скопировать все Composition
				//
				//		// Собственно rowsOut, в который будем вставлять *[]struct
				//		rowsOutRV := reflect.Indirect(rowsOut.RV)
				//
				//		// Обработаем все строки в отфильтрованном []interface{}
				//		for i := 0; i < filteredRowsRVLen; i++ {
				//			filteredRow := filteredRowsRV.Index(i).Interface() // Получаем одну структуру в виде interface{}
				//			filteredRowRV := reflect.ValueOf(filteredRow)      // Текущий элемент массива в виде []struct
				//
				//			// Если фильтрация вернула ту же структуру, то можем взять ее напрямую
				//			if filteredRowRV.CanConvert(rowsOut.StructType) {
				//				rowsOutRV.Set(reflect.Append(rowsOutRV, filteredRowRV)) // добавляем []struct в slice rowsOut
				//			} else {
				//				return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' filtering - incompatible Struct type ExpectedType='%s', FilteringType='%s'", rows.Entity.Name, rowsOut.StructType.String(), reflect.TypeOf(filteredRow).String())).PrintfError()
				//			}
				//		}
				//
				//		// Второй проход по наполненному массиву для формирования объектов
				//		rowsOutRVLen := rowsOutRV.Len()
				//		for i := 0; i < rowsOutRVLen; i++ {
				//			rowOutPtrRV := rowsOutRV.Index(i).Addr() // указатель на текущую структуру
				//			rowOut := rowsOut.NewFromRV(rowOutPtrRV, false)
				//			rowsOut.AppendObject(rowOut)
				//		}
				//
				//		_log.Info("SUCCESS FILTERING: requestID, entityName, inRows, filteredRows, duration", requestID, rows.Entity.Name, len(rows.Objects), filteredRowsRVLen, time.Now().Sub(tic))
				//		return rowsOut, nil
				//	}
				//} else {
				//	_log.Info("EMPTY FILTERING: requestID, entityName, inRows, filteredRows, duration", requestID, rows.Entity.Name, len(rows.Objects), 0, time.Now().Sub(tic))
				//	return nil, nil
				//}
			}
		}

		return nil, nil
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rows != nil && rows.Entity != nil {}", []interface{}{s, rows}).PrintfError()
}

// processEntityExpressions выполнить расчеты
func (s *Service) processEntityExpressions(requestID uint64, rowIn *_meta.Object, row *_meta.Object, action _meta.ExprAction, mess *_mes.Messages) (err error) {
	if s != nil && row != nil && row.Entity != nil {

		tic := time.Now()

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, requestID, "processFieldsExpressionsPtr", row.Entity.Name)
			}
		}()

		_log.Debug("START: requestID, entityName, action", requestID, row.Entity.Name, action)

		// по всем выражениям, зарегистрированных на полях
		for _, expr := range row.Entity.Exprs {

			// Только выражения, которые применимы к типу запроса
			if !expr.CheckAction(action) {
				continue
			}

			if expr.Type == _meta.EXPR_FILTER {
				// Вычислим
				if output, err := expr.FilterStruct(requestID, row); err != nil {
					mess.AddTypedMessageErr(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, err, row.Entity.Name, "", expr.Name)
				} else {
					_log.Debug("Success filter: entityName, exprName, action, output", row.Entity.Name, expr.Name, action, output)
				}
			}
		}

		if mess.HasAnyError() {
			_log.Debug("ERROR: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
		} else {
			_log.Debug("SUCCESS: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
		}
		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && row!= nil && row.Entity  != nil {}", []interface{}{s, row}).PrintfError()
}

// filterSlice - вернуть новый набор строк по отфильтрованным
func (s *Service) constructFilteredSlice(requestID uint64, filteredRows interface{}, rows *_meta.Object) (rowsOut *_meta.Object, err error) {
	if s != nil && rows != nil && rows.Entity != nil {

		tic := time.Now()

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, requestID, "processEntityFiltering", rows.Entity.Name)
			}
		}()

		_log.Debug("START: entityName", requestID, rows.Entity.Name)

		if filteredRows != nil {
			// Отфильтрованные строки, из которого будем считывать данные []interface{}
			filteredRowsRV := reflect.ValueOf(filteredRows)

			// Количество отфильтрованных строк больше 0
			if filteredRowsRVLen := filteredRowsRV.Len(); filteredRowsRVLen > 0 {

				// Создадим новый rowsOut под тот же тип данных и набор полей
				rowsOut, err = s.newSliceRestrict(requestID, rows.Entity, rows.Fields, rows.Options)
				if err != nil {
					return nil, err
				}
				rowsOut.CopyAssociationFrom(rows) // Скопировать все Association
				rowsOut.CopyCompositionFrom(rows) // Скопировать все Composition

				// Собственно rowsOut, в который будем вставлять *[]struct
				rowsOutRV := reflect.Indirect(rowsOut.RV)

				// Обработаем все строки в отфильтрованном []interface{}
				for i := 0; i < filteredRowsRVLen; i++ {
					filteredRow := filteredRowsRV.Index(i).Interface() // Получаем одну структуру в виде interface{}
					filteredRowRV := reflect.ValueOf(filteredRow)      // Текущий элемент массива в виде []struct

					// Если фильтрация вернула ту же структуру, то можем взять ее напрямую
					if filteredRowRV.CanConvert(rowsOut.StructType) {
						rowsOutRV.Set(reflect.Append(rowsOutRV, filteredRowRV)) // добавляем []struct в slice rowsOut
					} else {
						return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' filtering - incompatible Struct type ExpectedType='%s', FilteringType='%s'", rows.Entity.Name, rowsOut.StructType.String(), reflect.TypeOf(filteredRow).String())).PrintfError()
					}
				}

				// Второй проход по наполненному массиву для формирования объектов
				rowsOutRVLen := rowsOutRV.Len()
				for i := 0; i < rowsOutRVLen; i++ {
					rowOutPtrRV := rowsOutRV.Index(i).Addr() // указатель на текущую структуру
					rowOut := rowsOut.NewFromRV(rowOutPtrRV, false)
					rowsOut.AppendObject(rowOut)
				}

				_log.Debug("SUCCESS FILTERING: requestID, entityName, inRows, filteredRows, duration", requestID, rows.Entity.Name, len(rows.Objects), filteredRowsRVLen, time.Now().Sub(tic))
				return rowsOut, nil
			}
		} else {
			_log.Debug("EMPTY FILTERING: requestID, entityName, inRows, filteredRows, duration", requestID, rows.Entity.Name, len(rows.Objects), 0, time.Now().Sub(tic))
			return nil, nil
		}

		return nil, nil
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rows != nil && rows.Entity != nil {}", []interface{}{s, rows}).PrintfError()
}

//
//// processFieldsExpressionsPtr выполнить расчет полей
//func (s *Service) processFieldsExpressionsPtr(requestID uint64, row.Entity *_meta.Entity, outFields _meta.fieldsMap, rowInPtr interface{}, rowOutPtr interface{}, action _meta.ExprAction, mess *_mes.Messages) (err error) {
//	if s != nil && s.storageMap != nil && row.Entity != nil && rowOutPtr != nil {
//
//		tic := time.Now()
//
//		// Функция восстановления после паники в reflect
//		defer func() {
//			r := recover()
//			if r != nil {
//				err = _recover.GetRecoverError(r, requestID, "processFieldsExpressionsPtr", row.Entity.Name)
//			}
//		}()
//
//		_log.Debug("START: requestID, entityName, action", requestID, row.Entity.Name, action)
//
//		for _, expr := range row.Entity.fieldsExpr {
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
//					return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - incorrect action type. Allowed only 'PUT', 'GET'", row.Entity.Name)).PrintfError()
//				}
//
//				if expr.Type == _meta.EXPR_CALCULATE {
//					// Вычислим поля
//					if output, err := expr.CalculatePtr(requestID, reflect.ValueOf(rowOutPtr)); err != nil {
//						mess.AddTypedMessage(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, row.Entity.Name, expr.field.Name, expr.Name, err.Error())
//					} else {
//						_log.Debug("Success calculate: entityName, fieldName, action, output", row.Entity.Name, expr.Name, action, output)
//					}
//				} else if expr.Type == _meta.EXPR_COPY && rowInPtr != nil {
//					// Скопируем поля из входной структуры, если ее нет - то не считать ошибкой
//					if output, err := expr.CopyPtr(requestID, reflect.ValueOf(rowInPtr), reflect.ValueOf(rowOutPtr)); err != nil {
//						mess.AddTypedMessage(requestID, _mes.MES_FIELD_CALCULATION_COMMON_ERROR, row.Entity.Name, expr.field.Name, expr.Name, err.Error())
//					} else {
//						_log.Debug("Success copy: entityName, fieldName, action, output", row.Entity.Name, expr.Name, action, output)
//					}
//				}
//			}
//		}
//
//		if mess.HasAnyError() {
//			_log.Debug("ERROR: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
//		} else {
//			_log.Debug("SUCCESS: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
//		}
//		return nil
//	}
//	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && row.Entity != nil && rowOutPtr != nil {}", []interface{}{s, row.Entity, rowOutPtr}).PrintfError()
//}
