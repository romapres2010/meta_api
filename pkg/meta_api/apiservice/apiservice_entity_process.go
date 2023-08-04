package apiservice

import (
	"context"
	"fmt"
	"time"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	_mes "github.com/romapres2010/meta_api/pkg/common/message"
	_meta "github.com/romapres2010/meta_api/pkg/common/meta"

	storage "github.com/romapres2010/meta_api/pkg/meta_api/storageservice"
)

// processGet - обработка одной строки при считывании данных, включая валидацию
func (s *Service) processGet(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, processOptions *ProcessOptions, rowIn *_meta.Object, rowOut *_meta.Object, queryOptions storage.QueryOptions, useCache bool, embedError bool, validate bool, outTrace bool, keepRLock bool, action _meta.ExprAction, cascadeUp int, cascadeDown int, mess *_mes.Messages, errors *_err.Errors) (err error) {

	if s != nil && entity != nil && rowOut != nil && entity == rowOut.Entity && processOptions != nil {

		tic := time.Now()
		_log.Debug("START: requestID, entityName", requestID, entity.Name)

		// Обрабатываем только структуры
		if rowOut.IsSlice {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut.IsSlice {}", []interface{}{s, entity, rowOut}).PrintfError()
		} else {

			// Обработать FK M:1 - при отрицательном cascadeUp - обрабатываем все уровни без ограничений
			if len(entity.AssociationMap()) > 0 && (cascadeUp > 0 || cascadeUp < 0) {
				//  уровень уменьшаем на 1, 0 - означает только себя
				if err = s.processGetAssociation(ctx, requestID, txExternalId, entity, processOptions, rowOut, queryOptions, useCache, embedError, validate, outTrace, keepRLock, cascadeUp-1, 0, mess); err != nil {
					errors.Append(requestID, err)
				}
			}

			// Обработать FK 1:M - при отрицательном cascadeDown - обрабатываем все уровни без ограничений
			if len(entity.CompositionMap()) > 0 && (cascadeDown > 0 || cascadeDown < 0) {
				//  уровень уменьшаем на 1, 0 - означает только себя
				if err = s.processGetComposition(ctx, requestID, txExternalId, entity, processOptions, rowOut, queryOptions, useCache, embedError, validate, outTrace, keepRLock, 0, cascadeDown-1, mess); err != nil {
					errors.Append(requestID, err)
				}
			}

			// Вычисляемые поля
			if err = s.processFieldsExpressions(requestID, entity, rowIn, rowOut, action, mess); err != nil {
				errors.Append(requestID, err)
			}

			// TODO - в какой момент вызывать валидацию
			// Валидация данных
			if validate && s.validator != nil {
				if err = s.validator.ValidateStructByEntity(requestID, entity, rowOut, mess); err != nil {
					errors.Append(requestID, err)
				}
			}

			if len(*errors) > 0 || mess.HasAnyError() {
				_log.Debug("ERROR: requestID, entityName, duration, errors", requestID, entity.Name, time.Now().Sub(tic), errors)

				if embedError { // Встраиваем ошибки в тело данных

					if mess.HasAnyError() {
						mesErrors := mess.GetMessages().Errors(outTrace, 3) // Соберем сообщения в набор ошибок
						errors.AppendErrors(requestID, mesErrors)
					}

					if err = rowOut.SetErrorValue(errors); err != nil {
						errors.Append(requestID, err)
					}
				}
			} else {
				_log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
			}
			return nil
		}
	}

	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil && rowOut != nil && entity == rowOut.Entity && processOptions != nil {}", []interface{}{s, entity, rowOut, processOptions}).PrintfError()
}

// processPost - рекурсивная пост обработка, включая валидацию и вычисление полей
func (s *Service) processPost(requestID uint64, entity *_meta.Entity, processOptions *ProcessOptions, objectIn *_meta.Object, object *_meta.Object, embedError bool, validate bool, outTrace bool, action _meta.ExprAction, mess *_mes.Messages, errors *_err.Errors) (err error) {
	if s != nil && entity != nil && object != nil && entity == object.Entity && processOptions != nil {

		tic := time.Now()

		_log.Debug("START: requestID, entityName, object.IsSlice", requestID, entity.Name, object.IsSlice)

		if object.IsSlice {

			sliceObject := object // обработка массива - slice

			for _, row := range sliceObject.Objects {
				localErrors := _err.Errors{}
				if err = s.processPost(requestID, row.Entity, processOptions, objectIn, row, embedError, validate, outTrace, action, mess, &localErrors); err != nil {
					errors.Append(requestID, err)
				} else {
					if !embedError { // Не встраиваем ошибки в тело данных
						errors.AppendErrors(requestID, localErrors)
					}
				}
			}

		} else {

			rowObject := object // обработка одного объекта - struct

			// Вычисляемые поля
			if err = s.processFieldsExpressions(requestID, entity, objectIn, rowObject, action, mess); err != nil {
				errors.Append(requestID, err)
			}

			// Валидация данных
			if validate && s.validator != nil {
				if err = s.validator.ValidateStructByEntity(requestID, entity, rowObject, mess); err != nil {
					errors.Append(requestID, err)
				}
			}

			// Обработать Association
			for _, associationRow := range rowObject.AssociationMap {
				localErrors := _err.Errors{}
				if err = s.processPost(requestID, associationRow.Entity, processOptions, objectIn, associationRow, embedError, validate, outTrace, action, mess, &localErrors); err != nil {
					errors.Append(requestID, err)
				} else {
					if !embedError { // Не встраиваем ошибки в тело данных
						errors.AppendErrors(requestID, localErrors)
					}
				}
			}

			// Обработать Composition
			for composition, compositionRows := range rowObject.CompositionMap {
				localErrors := _err.Errors{}
				if err = s.processPost(requestID, compositionRows.Entity, processOptions, objectIn, compositionRows, embedError, validate, outTrace, action, mess, &localErrors); err != nil {
					errors.Append(requestID, err)
				} else {
					if !embedError { // Не встраиваем ошибки в тело данных
						errors.AppendErrors(requestID, localErrors)
					}
				}

				// Фильтрация Composition
				if compositionRowsOut, err := s.processCompositionFiltering(requestID, entity, nil, rowObject, compositionRows, composition, action, mess); err != nil {
					errors.Append(requestID, err)
				} else {
					// Переопределим текущую композицию после фильтрации
					rowObject.CompositionMap[composition] = compositionRowsOut
				}
			}

			//// Вычисления на уровне сущности
			//if err = s.processEntityExpressions(requestID, entity, nil, rowObject, action, mess); err != nil {
			//	errors.Append(requestID, err)
			//}

			// Встроить ошибку
			if len(*errors) > 0 || mess.HasAnyError() {
				_log.Debug("ERROR: requestID, entityName, duration, errors", requestID, entity.Name, time.Now().Sub(tic), errors)

				if embedError { // Встраиваем ошибки в тело данных

					if mess.HasAnyError() {
						mesErrors := mess.GetMessages().Errors(outTrace, 3) // Соберем сообщения в набор ошибок
						errors.AppendErrors(requestID, mesErrors)
					}

					if err = rowObject.SetErrorValue(errors); err != nil {
						return err
					}
				} else {
					return errors.Error(requestID, fmt.Sprintf("processPost '%s' - ERROR", entity.Name))
				}
			} else {
				_log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
			}
		}

		return nil
	}

	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil && object != nil && entity == object.Entity && processOptions != nil {}", []interface{}{s, entity, object, processOptions}).PrintfError()
}

//
//// processPut - рекурсивная обработка при выполнении Put, включая валидацию и вычисление полей
//func (s *Service) processPut(requestID uint64, entity *_meta.Entity, rowIn *_meta.Object, object *_meta.Object, embedError bool, validate bool, outTrace bool, action _meta.ExprAction, mess *_mes.Messages, errors *_err.Errors) (err error) {
//
//	if s != nil && entity != nil && object != nil && entity == object.Entity {
//
//		tic := time.Now()
//
//		_log.Debug("START: requestID, entityName, object.IsSlice", requestID, entity.Name, object.IsSlice)
//
//		if object.IsSlice {
//
//			for _, row := range object.Objects {
//				localErrors := _err.Errors{}
//				if err = s.processPut(requestID, row.Entity, rowIn, row, embedError, validate, outTrace, action, mess, &localErrors); err != nil {
//					errors.Append(requestID, err)
//				} else {
//					if !embedError { // Не встраиваем ошибки в тело данных
//						errors.AppendErrors(requestID, localErrors)
//					}
//				}
//			}
//		} else {
//
//			// Обработать Association
//			for _, row := range object.AssociationMap {
//				localErrors := _err.Errors{}
//				if err = s.processPut(requestID, row.Entity, rowIn, row, embedError, validate, outTrace, action, mess, &localErrors); err != nil {
//					errors.Append(requestID, err)
//				} else {
//					if !embedError { // Не встраиваем ошибки в тело данных
//						errors.AppendErrors(requestID, localErrors)
//					}
//				}
//			}
//
//			// Обработать Composition
//			for _, row := range object.CompositionMap {
//				localErrors := _err.Errors{}
//				if err = s.processPut(requestID, row.Entity, rowIn, row, embedError, validate, outTrace, action, mess, &localErrors); err != nil {
//					errors.Append(requestID, err)
//				} else {
//					if !embedError { // Не встраиваем ошибки в тело данных
//						errors.AppendErrors(requestID, localErrors)
//					}
//				}
//			}
//
//			// Вычисляемые поля
//			if err = s.processFieldsExpressions(requestID, entity, rowIn, object, action, mess); err != nil {
//				errors.Append(requestID, err)
//			}
//
//			// Валидация данных
//			if validate && s.validator != nil {
//				if err = s.validator.ValidateStructByEntity(requestID, entity, object, mess); err != nil {
//					errors.Append(requestID, err)
//				}
//			}
//
//			// Встроить ошибку
//			if len(*errors) > 0 || mess.HasAnyError() {
//				_log.Debug("ERROR: requestID, entityName, duration, errors", requestID, entity.Name, time.Now().Sub(tic), errors)
//
//				if embedError { // Встраиваем ошибки в тело данных
//
//					if mess.HasAnyError() {
//						mesErrors := mess.GetMessages().Errors(outTrace, 3) // Соберем сообщения в набор ошибок
//						errors.AppendErrors(requestID, mesErrors)
//					}
//
//					if err = entity.SetErrorValue(object, errors); err != nil {
//						return err
//					}
//				}
//			} else {
//				_log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
//			}
//		}
//
//		return nil
//	}
//
//	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil && object != nil && entity == object.Entity {}", []interface{}{s, entity, object}).PrintfError()
//}
