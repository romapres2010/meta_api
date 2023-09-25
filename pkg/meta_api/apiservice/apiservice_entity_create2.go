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

// createMultiInterfaceUnsafe создать строки во внешнем сервисе
func (s *Service) createMultiInterfaceUnsafe(ctx context.Context, requestID uint64, action Action, entity *_meta.Entity, options *_meta.Options, rowsInI []interface{}, cascadeUp int, cascadeDown int, useCache bool) (rowsOut *_meta.Object, err error, errors _err.Errors) {
	if s != nil && rowsInI != nil {

		tic := time.Now()
		innerErrors := _err.Errors{} // Ошибки вложенных методов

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
				err = _recover.GetRecoverError(r, requestID, "createMultiUnsafe", entity.Name)
			}
		}()

		// Разрешено ли запрашивать
		if entity.Modify.CreateRestrict {
			return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to create", entity.Name)), errors
		}

		// Собственно slice, из которого будем считывать данные
		rowsInIValueLen := len(rowsInI)

		// Сформировать выходную структуру - slice []interface{}, так как на вход могли прийти разные структуры
		if rowsOut, err = s.newSliceAnyRestrict(requestID, entity, options, 0, rowsInIValueLen); err != nil {
			return nil, err, errors
		}

		// Собственно slice, в который будем вставлять
		rowsOutRV := reflect.Indirect(rowsOut.RV)

		{ // Обработаем все строки во входной структуре
			for i := 0; i < rowsInIValueLen; i++ {
				rowInI := rowsInI[i]

				var rowOut *_meta.Object
				{ // обработать строку во внешнем сервисе
					localErrors := _err.Errors{} // локальные ошибки вложенного метода
					if rowOut, err, localErrors = s.createSingleInterfaceUnsafe(ctx, requestID, action, entity, options, rowInI, cascadeUp, cascadeDown, false); err != nil {
						// Если ошибки встраиваем, то добавить структуру ответа в общий список
						if options.Global.EmbedError && rowOut != nil {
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
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowsInI != nil {}", []interface{}{s, rowsInI}).PrintfError(), errors
}

// createSingleUnsafe создать строку во внешнем сервисе
func (s *Service) createSingleInterfaceUnsafe(ctx context.Context, requestID uint64, action Action, entity *_meta.Entity, options *_meta.Options, rowInI interface{}, cascadeUp int, cascadeDown int, useCache bool) (rowOut *_meta.Object, err error, errors _err.Errors) {
	if s != nil && rowInI != nil {

		var rowIn *_meta.Object
		tic := time.Now()
		innerErrors := _err.Errors{} // Ошибки вложенных методов

		_log.Debug("START: requestID, entityName", requestID, entity.Name)

		// Консолидируем все ошибки
		defer func() {
			if innerErrors.HasError() {
				errors.AppendErrors(innerErrors)
			}
		}()

		restrictMarshalFields := false // Признак - ограничить поля теми, что пришли на вход в marshal
		setPKFromUK := false           // Признак - устанавливать PK по заполненному UK
		addCrossRef := false           // Признак - добавлять кросс ссылки composition-association
		addRefFields := false          // Признак - добавлять ссылочные поля для соответствующих Reference
		addUKFields := false           // Признак - добавлять поля всех UK
		checkExists := false
		checkNotExists := false

		switch action {
		case PERSIST_ACTION_CREATE:
			if entity.Modify.CreateRestrict {
				return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to create", entity.Name)), errors
			}
			restrictMarshalFields = false // Для Create НЕ ограничивать список полей, тем, что пришло на вход - вставляем всю структуру
			addCrossRef = true            // Для Create нужно включать кросс ссылки на родителя
			setPKFromUK = false           // Для Create НЕ нужно искать и подменять PK по  UK
			addRefFields = false          // Для Create НЕ нужно добавлять ссылочные поля, чтобы разбирались Association
			addUKFields = false           // Для Create НЕ нужно добавлять поля UK
			checkExists = true
			checkNotExists = false

		case PERSIST_ACTION_UPDATE:
			if entity.Modify.UpdateRestrict {
				return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - forbiden to update", entity.Name)), errors
			}
			restrictMarshalFields = true // Для Update ограничивать список полей, тем, что пришло на вход
			addCrossRef = false          // Для Update НЕ нужно включать кросс ссылки на родителя
			setPKFromUK = true           // Для Update нужно искать и подменять PK по  UK
			addRefFields = true          // Для Update нужно добавлять ссылочные поля, чтобы разбирались Association
			addUKFields = true           // Для Update нужно добавлять поля UK TODO - добавить входной параметр [persist_by_uk]
			checkExists = false
			checkNotExists = true

		default:
			return nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - 'createSingleInterfaceUnsafe' incorrect action '%s'", entity.Name, action)), errors
		}

		// Marshal - каскадная обработка, вычисления - валидацию не делать
		if !errors.HasError() && !innerErrors.HasError() {

			// Сформировать struct из map[string]interface{} и скопировать только нужные поля
			if rowIn, err = s.marshalMap(requestID, entity, options, rowInI, restrictMarshalFields, addRefFields, addUKFields); err != nil {
				return nil, err, errors
			}

			{ // Разбираем сообщение
				localErrors := _err.Errors{} // локальные ошибки вложенного метода
				if err, localErrors = s.processMarshal(ctx, requestID, rowIn, action, _meta.EXPR_ACTION_NONE, cascadeUp, cascadeDown, &processOptions{validate: false, calculate: true, addCrossRef: false, composition: true, restrictMarshalFields: restrictMarshalFields, addRefFields: addRefFields, addUKFields: addUKFields}); err != nil {
					errors.Append(requestID, err)
				}
				innerErrors.AppendErrors(localErrors)
			} // Разбираем сообщение

			//return rowIn, err, errors

			{ // Подготавливаем сообщение к persist
				localErrors := _err.Errors{} // локальные ошибки вложенного метода
				if err, localErrors = s.processPostMarshal(ctx, requestID, rowIn, action, _meta.EXPR_ACTION_NONE, cascadeUp, cascadeDown, &processOptions{validate: false, calculate: true, addCrossRef: addCrossRef, composition: true, setPKFromUK: setPKFromUK}); err != nil {
					errors.Append(requestID, err)
				}
				innerErrors.AppendErrors(localErrors)
			} // Подготавливаем сообщение к persist

			//return rowIn, err, errors
		}

		// Постобработка Marshal - каскадная обработка, вычисления, валидация, фильтрация
		if !errors.HasError() && !innerErrors.HasError() {
			//
			//if action == PERSIST_ACTION_CREATE {
			//	checkExists = true
			//	checkNotExists = false
			//} else if action == PERSIST_ACTION_UPDATE {
			//	checkExists = false
			//	checkNotExists = true
			//}

			//{ // Делаем вычисления POST_MARSHAL
			//	localErrors := _err.Errors{} // локальные ошибки вложенного метода
			//	if err, localErrors = s.processPost(ctx, requestID, rowIn, action, _meta.EXPR_ACTION_POST_MARSHAL, false, true, false, false, false, findFromKey); err != nil {
			//		errors.Append(requestID, err)
			//	}
			//	innerErrors.AppendErrors(localErrors)
			//} // Делаем делаем вычисления POST_MARSHAL
			//
			//{ // Делаем вычисления
			//	localErrors := _err.Errors{} // локальные ошибки вложенного метода
			//	if err, localErrors = s.processPost(ctx, requestID, rowIn, action, _meta.EXPR_ACTION_PRE_PUT, false, true, false, false, false, false); err != nil {
			//		errors.Append(requestID, err)
			//	}
			//	innerErrors.AppendErrors(localErrors)
			//} // Делаем вычисления

			// TODO - для update делать отдельный проход для поиска существующих ключей и подмены PK
			{ // Делаем, валидацию, проверяем наличие записей
				localErrors := _err.Errors{} // локальные ошибки вложенного метода
				if err, localErrors = s.processPost(ctx, requestID, rowIn, action, _meta.EXPR_ACTION_NONE, true, false, false, checkExists, checkNotExists, false); err != nil {
					//if err, localErrors = s.processPost(ctx, requestID, rowIn, action, _meta.EXPR_ACTION_NONE, false, false, false, checkExists, checkNotExists, false); err != nil {
					errors.Append(requestID, err)
				}
				innerErrors.AppendErrors(localErrors)
			} // Делаем, валидацию, проверяем наличие записей
		}

		// Если требуется сохранение
		if options.Global.Persist {
			if !errors.HasError() && !innerErrors.HasError() {

				localCtx := ctx // Контекст, в котором будем создавать
				isGlobalTx := options.Global.TxExternal != 0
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
					if rowOut, err, localErrors = s.persistSingleUnsafe(localCtx, requestID, action, rowIn, cascadeUp, cascadeDown, useCache); err != nil {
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
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowInI != nil {}", []interface{}{s, rowInI}).PrintfError(), errors
}
