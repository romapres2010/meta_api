package apiservice

import (
	"fmt"
	"time"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	_mes "github.com/romapres2010/meta_api/pkg/common/message"
	_meta "github.com/romapres2010/meta_api/pkg/common/meta"

	storage "github.com/romapres2010/meta_api/pkg/meta_api/storageservice"
)

// processPost - рекурсивная пост обработка, включая валидацию и вычисление полей
func (s *Service) processPost(requestID uint64, entity *_meta.Entity, processOptions *_meta.Options, objectIn *_meta.Object, object *_meta.Object, queryOptions storage.QueryOptions, action _meta.ExprAction, mess *_mes.Messages, errors *_err.Errors) (err error) {
	if s != nil && entity != nil && object != nil && entity == object.Entity && processOptions != nil {

		tic := time.Now()

		_log.Debug("START: requestID, entityName, object.IsSlice", requestID, entity.Name, object.IsSlice)

		if object.IsSlice {

			sliceObject := object // обработка массива - slice

			for _, row := range sliceObject.Objects {
				localErrors := _err.Errors{}
				if err = s.processPost(requestID, row.Entity, row.Options, nil, row, queryOptions, action, mess, &localErrors); err != nil {
					errors.Append(requestID, err)
				} else {
					if !processOptions.EmbedError { // Не встраиваем ошибки в тело данных
						errors.AppendErrors(requestID, localErrors)
					}
				}
			}

		} else {

			rowObject := object // обработка одного объекта - struct

			// Вычисляемые поля
			if err = s.processFieldsExpressions(requestID, entity, nil, rowObject, action, mess); err != nil {
				errors.Append(requestID, err)
			}

			// Валидация данных
			if processOptions.Validate && s.validator != nil {
				if err = s.validator.ValidateStructByEntity(requestID, entity, rowObject, mess); err != nil {
					errors.Append(requestID, err)
				}
			}

			// Обработать Association
			for _, associationRow := range rowObject.AssociationMap {
				localErrors := _err.Errors{}
				if err = s.processPost(requestID, associationRow.Entity, associationRow.Options, nil, associationRow, queryOptions, action, mess, &localErrors); err != nil {
					errors.Append(requestID, err)
				} else {
					if !processOptions.EmbedError { // Не встраиваем ошибки в тело данных
						errors.AppendErrors(requestID, localErrors)
					}
				}
			}

			// Обработать Composition
			for composition, compositionRows := range rowObject.CompositionMap {
				localErrors := _err.Errors{}
				if err = s.processPost(requestID, compositionRows.Entity, compositionRows.Options, nil, compositionRows, queryOptions, action, mess, &localErrors); err != nil {
					errors.Append(requestID, err)
				} else {
					if !processOptions.EmbedError { // Не встраиваем ошибки в тело данных
						errors.AppendErrors(requestID, localErrors)
					}
				}

				// Выполним статическую фильтрацию
				if processOptions.Filter {
					for _, expr := range composition.Exprs {

						// Только выражения, которые применимы к типу запроса
						if !expr.CheckAction(action) {
							continue
						}

						// Фильтрация Composition
						if compositionRowsOut, err := s.processCompositionFiltering(requestID, compositionRows.Entity, compositionRows.Options, expr, nil, rowObject, compositionRows, composition, action, mess); err != nil {
							errors.Append(requestID, err)
						} else {
							// Переопределим текущую композицию после фильтрации
							rowObject.CompositionMap[composition] = compositionRowsOut
						}
					}
				}

				// Если в опциях есть динамическая фильтрация, то отработаем ее
				if processOptions.FilterExprs != nil {

					// Если определено выражение для расчета composition - выполним его
					if expr, ok := processOptions.FilterExprs[composition]; ok {

						// Только выражения, которые применимы к типу запроса
						if !expr.CheckAction(action) {
							continue
						}

						// Фильтрация Composition
						if compositionRowsOut, err := s.processCompositionFiltering(requestID, entity, compositionRows.Options, expr, nil, rowObject, compositionRows, composition, action, mess); err != nil {
							errors.Append(requestID, err)
						} else {
							// Переопределим текущую композицию после фильтрации
							rowObject.CompositionMap[composition] = compositionRowsOut
						}
					}
				}
			}

			//// Вычисления на уровне сущности
			//if err = s.processEntityExpressions(requestID, entity, nil, rowObject, action, mess); err != nil {
			//	errors.Append(requestID, err)
			//}

			// Встроить ошибку
			if len(*errors) > 0 || mess.HasAnyError() {
				_log.Debug("ERROR: requestID, entityName, duration, errors", requestID, entity.Name, time.Now().Sub(tic), errors)

				if processOptions.EmbedError { // Встраиваем ошибки в тело данных

					if mess.HasAnyError() {
						mesErrors := mess.GetMessages().Errors(processOptions.OutTrace, 3) // Соберем сообщения в набор ошибок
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
