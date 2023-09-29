package apiservice

import (
	"context"
	"fmt"
	"reflect"
	"time"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	_meta "github.com/romapres2010/meta_api/pkg/common/meta"
	_metrics "github.com/romapres2010/meta_api/pkg/common/metrics"
	_recover "github.com/romapres2010/meta_api/pkg/common/recover"

	_storage "github.com/romapres2010/meta_api/pkg/meta_api/storageservice"
)

// createMultiUnsafeOld создать строки во внешнем сервисе
func (s *Service) createMultiUnsafeOld(ctx context.Context, requestID uint64, action Action, rowsIn *_meta.Object, cascadeUp int, cascadeDown int, useCache bool) (rowsOut *_meta.Object, err error, errors _err.Errors) {
	if s != nil && rowsIn != nil {

		tic := time.Now()
		innerErrors := _err.Errors{} // Ошибки вложенных методов
		entity := rowsIn.Entity

		_log.Debug("START: requestID, entityName", requestID, entity.Name)

		// Консолидируем все ошибки
		defer func() {
			if innerErrors.HasError() {
				errors.AppendErrors(innerErrors)
			}
		}()

		// Функция восстановления после паники в reflect
		defer func() {
			if r := recover(); r != nil {
				rowsOut = nil
				err = _recover.GetRecoverError(r, requestID, "createMultiUnsafeOld", entity.Name)
			}
		}()

		// Обрабатываем только slice
		if !rowsIn.IsSlice {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if !rowIn.IsSlice {}", []interface{}{s, rowsIn}).PrintfError(), errors
		}

		// Разрешено ли запрашивать
		if entity.Modify.CreateRestrict {
			return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to create", entity.Name)), errors
		}

		// Собственно slice, из которого будем считывать данные
		rowsInValue := reflect.Indirect(rowsIn.RV)
		rowsInValueLen := rowsInValue.Len()

		// Временный объект, в который будем копировать элементы slice для дальнейшей обработки
		var rowInTmp *_meta.Object
		rowInTmp, err = s.newRowRestrict(requestID, entity, rowsIn.Options)
		if err != nil {
			return nil, err, errors
		}

		// Сформировать выходную структуру - указатель на slice
		if rowsOut, err = s.newSliceRestrict(requestID, entity, rowsIn.Options, 0, rowsInValueLen); err != nil {
			return nil, err, errors
		}

		// Собственно slice, в который будем вставлять
		rowsOutRV := reflect.Indirect(rowsOut.RV)

		{ // Обработаем все строки во входной структуре
			for i := 0; i < rowsInValueLen; i++ {
				rowInPtrValue := rowsInValue.Index(i) // указатель на текущую структуру
				rowInTmp.SetFromRV(rowInPtrValue)     // Инициируем временный объект

				var rowOut *_meta.Object
				{ // обработать строку во внешнем сервисе
					localErrors := _err.Errors{} // локальные ошибки вложенного метода
					if rowOut, err, localErrors = s.createSingleUnsafeOld(ctx, requestID, action, rowInTmp, cascadeUp, cascadeDown, false); err != nil {
						// Если ошибки встраиваем, то добавить структуру ответа в общий список
						if rowsIn.Options.Global.EmbedError && rowOut != nil {
							rowsOutRV.Set(reflect.Append(rowsOutRV, rowOut.RV)) // добавляем в slice структуру из указателя - ошибки встроены
						} else {
							errors.Append(requestID, err) // Ошибки не встраиваем - накапливаем
						}
					} else {
						rowsOutRV.Set(reflect.Append(rowsOutRV, rowOut.RV)) // Успешная обработка - добавляем в slice структуру из указателя
					}
					innerErrors.AppendErrors(localErrors)
				} // обработать строку во внешнем сервисе
			}
		} // Обработаем все строки во входной структуре

		_metrics.IncMetaCountVec("CreateMulti", entity.Name)
		_metrics.AddMetaDurationVec("CreateMulti", entity.Name, time.Now().Sub(tic))
		_metrics.AddMetaDuration(time.Now().Sub(tic))

		if errors.HasError() {
			return nil, errors.Error(requestID, fmt.Sprintf("Entity '%s' - error 'Create multi'", entity.Name)), errors
		} else {
			return rowsOut, nil, errors
		}
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowsIn != nil {}", []interface{}{s, rowsIn}).PrintfError(), errors
}

// createSingleUnsafeOld создать строку во внешнем сервисе
func (s *Service) createSingleUnsafeOld(ctx context.Context, requestID uint64, action Action, rowIn *_meta.Object, cascadeUp int, cascadeDown int, useCache bool) (rowOut *_meta.Object, err error, errors _err.Errors) {
	if s != nil && rowIn != nil {

		tic := time.Now()
		innerErrors := _err.Errors{} // Ошибки вложенных методов
		entity := rowIn.Entity

		_log.Debug("START: requestID, entityName", requestID, entity.Name)

		// Консолидируем все ошибки
		defer func() {
			if innerErrors.HasError() {
				errors.AppendErrors(innerErrors)
			}
		}()

		switch action {
		//case PERSIST_ACTION_CREATE, PERSIST_ACTION_UPDATE:
		case PERSIST_ACTION_CREATE:
		default:
			return nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Keys [%s] - incorrect action '%s'", rowIn.Entity.Name, rowIn.KeysValueString(), action)), errors
		}

		// Обрабатываем только структуры
		if rowIn.IsSlice {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowIn.IsSlice {}", []interface{}{s, rowIn}).PrintfError(), errors
		}

		// Разрешено ли создавать
		if entity.Modify.CreateRestrict {
			return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to create", entity.Name)), errors
		}

		// Предобработка Marshal - каскадная обработка, вычисления - валидацию не делать
		if !errors.HasError() && !innerErrors.HasError() {

			// Вычисляемые поля перед обработкой текущего объекта без рекурсии
			if !rowIn.Options.Global.SkipCalculation {
				if err = s.processExprs(ctx, requestID, nil, rowIn, _meta.EXPR_ACTION_PRE_MARSHAL); err != nil {
					errors.Append(requestID, err)
				}
			}

			{ // Разбираем сообщение, делаем вычисления PRE_MARSHAL, POST_MARSHAL
				localErrors := _err.Errors{} // локальные ошибки вложенного метода
				if err, localErrors = s.processPostMarshal(ctx, requestID, rowIn, action, _meta.EXPR_ACTION_NONE, cascadeUp, cascadeDown, &processOptions{validate: false, calculate: true, addCrossRef: true, isComposition: true}); err != nil {
					errors.Append(requestID, err)
				}
				innerErrors.AppendErrors(localErrors)
			} // Разбираем сообщение, делаем вычисления PRE_MARSHAL, POST_MARSHAL
		}

		// Постобработка Marshal - каскадная обработка, вычисления, валидация, фильтрация
		if !errors.HasError() && !innerErrors.HasError() {
			checkExists := false
			checkNotExists := false
			setPKFromUK := false

			if action == PERSIST_ACTION_CREATE {
				checkExists = true
				checkNotExists = false
				setPKFromUK = false
				//} else if action == PERSIST_ACTION_UPDATE {
				//	checkExists = false
				//	checkNotExists = true
				//	setFromKey = true
			}

			{ // Делаем вычисления POST_MARSHAL
				localErrors := _err.Errors{} // локальные ошибки вложенного метода
				if err, localErrors = s.processPost(ctx, requestID, rowIn, action, _meta.EXPR_ACTION_POST_MARSHAL, false, true, false, false, false, setPKFromUK); err != nil {
					errors.Append(requestID, err)
				}
				innerErrors.AppendErrors(localErrors)
			} // Делаем делаем вычисления POST_MARSHAL

			{ // Делаем вычисления
				localErrors := _err.Errors{} // локальные ошибки вложенного метода
				if err, localErrors = s.processPost(ctx, requestID, rowIn, action, _meta.EXPR_ACTION_PRE_PUT, false, true, false, false, false, false); err != nil {
					errors.Append(requestID, err)
				}
				innerErrors.AppendErrors(localErrors)
			} // Делаем вычисления

			{ // Делаем, валидацию, проверяем наличие записей
				localErrors := _err.Errors{} // локальные ошибки вложенного метода
				if err, localErrors = s.processPost(ctx, requestID, rowIn, action, _meta.EXPR_ACTION_NONE, true, false, false, checkExists, checkNotExists, setPKFromUK); err != nil {
					errors.Append(requestID, err)
				}
				innerErrors.AppendErrors(localErrors)
			} // Делаем, валидацию, проверяем наличие записей
		}

		// Если требуется сохранение
		if rowIn.Options.Global.Persist {
			if !errors.HasError() && !innerErrors.HasError() {

				localCtx := ctx // Контекст, в котором будем создавать
				isGlobalTx := rowIn.Options.Global.TxExternal != 0
				localTxId := uint64(0)
				var storage _storage.Service

				if !isGlobalTx {
					// Если не работаем в глобальной транзакции, то создадим новую локальную транзакцию
					if storage, err = s.getStorageByEntity(entity); err != nil {
						errors.Append(requestID, err)
					} else {
						// Проверим, что нет уже локальной транзакции в текущем контексте
						if txId := fromContextTxId(ctx); txId == 0 {
							// создаем новую транзакцию и помещаем в контекст
							if localTxId, err = storage.Begin(ctx, requestID); err != nil {
								errors.Append(requestID, err)
							} else {
								localCtx = contextWithTxId(ctx, localTxId)
							}
						}
					}
				}

				// Поместить данные в globalCache или внешнего источника
				if !errors.HasError() && !innerErrors.HasError() {
					localErrors := _err.Errors{} // локальные ошибки вложенного метода
					if rowOut, err, localErrors = s.persistSingleUnsafe(localCtx, requestID, action, rowIn, cascadeUp, cascadeDown, useCache, rowIn.Options); err != nil {
						errors.Append(requestID, err)
					}
					innerErrors.AppendErrors(localErrors)

					// Если работаем в локальной транзакции
					if localTxId != 0 && storage != nil {
						if localErrors.HasError() {
							if err = storage.Rollback(requestID, localTxId); err != nil {
								errors.Append(requestID, err)
							}
						} else {
							if err = storage.Commit(requestID, localTxId); err != nil {
								errors.Append(requestID, err)
							}
						}
					}
				} else {
					rowOut = rowIn // Вернем назад исходные данные для встраивания ошибки
				}
			} else {
				rowOut = rowIn // Сохранение не требуется - транслируем назад подготовленные и валидированные данные
			}

		} else {
			// Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
			if err = rowIn.SetXmlNameValueFromTag(); err != nil {
				errors.Append(requestID, err)
			}
			rowOut = rowIn // Сохранение не требуется - транслируем назад подготовленные и валидированные данные
		}

		_metrics.IncMetaCountVec("CreateSingle", entity.Name)
		_metrics.AddMetaDurationVec("CreateSingle", entity.Name, time.Now().Sub(tic))
		_metrics.AddMetaDuration(time.Now().Sub(tic))

		if errors.HasError() {
			err = s.processErrors(requestID, rowIn, errors, rowIn.Options.Global.EmbedError, "Create Single")
			return rowIn, err, errors
		} else {
			return rowOut, nil, errors
		}
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowIn != nil {}", []interface{}{s, rowIn}).PrintfError(), errors
}
