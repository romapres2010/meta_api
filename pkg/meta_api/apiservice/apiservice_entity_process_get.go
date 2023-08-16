package apiservice

import (
    "context"
    "time"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _mes "github.com/romapres2010/meta_api/pkg/common/message"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
)

// processGet - обработка одной строки при считывании данных, включая валидацию
func (s *Service) processGet(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, queryOptions _meta.QueryOptions, action _meta.ExprAction, cascadeUp int, cascadeDown int, mess *_mes.Messages, errors *_err.Errors) (err error) {

    if s != nil && rowOut != nil && rowOut.Entity != nil && rowOut.Options != nil {

        tic := time.Now()
        _log.Debug("START: requestID, EntityName", requestID, rowOut.Entity.Name)

        // Обрабатываем только структуры
        if rowOut.IsSlice {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut.IsSlice {}", []interface{}{s, rowOut}).PrintfError()
        } else {

            // Обработать FK M:1 - при отрицательном cascadeUp - обрабатываем все уровни без ограничений
            if len(rowOut.Entity.AssociationMap()) > 0 && (cascadeUp > 0 || cascadeUp < 0) {
                //  уровень уменьшаем на 1, 0 - означает только себя
                if err = s.processGetAssociation(ctx, requestID, rowOut, queryOptions, cascadeUp-1, 0, mess); err != nil {
                    errors.Append(requestID, err)
                }
            }

            // Обработать FK 1:M - при отрицательном cascadeDown - обрабатываем все уровни без ограничений
            if len(rowOut.Entity.CompositionMap()) > 0 && (cascadeDown > 0 || cascadeDown < 0) {
                //  уровень уменьшаем на 1, 0 - означает только себя
                if err = s.processGetComposition(ctx, requestID, rowOut, queryOptions, 0, cascadeDown-1, mess); err != nil {
                    errors.Append(requestID, err)
                }
            }

            // Вычисляемые поля
            if err = s.processFieldsExpressions(requestID, rowIn, rowOut, action, mess); err != nil {
                errors.Append(requestID, err)
            }

            // TODO - в какой момент вызывать валидацию
            // Валидация данных
            if rowOut.Options.Validate && s.validator != nil {
                if err = s.validator.ValidateObject(requestID, rowOut, mess); err != nil {
                    errors.Append(requestID, err)
                }
            }

            if len(*errors) > 0 || mess.HasAnyError() {
                _log.Debug("ERROR: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), errors)

                if rowOut.Options.EmbedError { // Встраиваем ошибки в тело данных

                    if mess.HasAnyError() {
                        mesErrors := mess.GetMessages().Errors(rowOut.Options.OutTrace, 3) // Соберем сообщения в набор ошибок
                        errors.AppendErrors(requestID, mesErrors)
                    }

                    if err = rowOut.SetErrorValue(errors); err != nil {
                        errors.Append(requestID, err)
                    }
                }
            } else {
                _log.Debug("SUCCESS: requestID, rowOut.EntityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))
            }
            return nil
        }
    }

    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowOut != nil && rowOut.Entity != nil && rowOut.Options != nil {}", []interface{}{s, rowOut}).PrintfError()
}

//
//// processPut - рекурсивная обработка при выполнении Put, включая валидацию и вычисление полей
//func (s *Service) processPut(requestID uint64, rowOut.Entity *_meta.Entity, rowIn *_meta.Object, rowOut *_meta.Object, embedError bool, validate bool, outTrace bool, action _meta.ExprAction, mess *_mes.Messages, errors *_err.Errors) (err error) {
//
//	if s != nil && rowOut.Entity != nil && rowOut != nil && rowOut.Entity == rowOut.Entity {
//
//		tic := time.Now()
//
//		_log.Debug("START: requestID, rowOut.EntityName, rowOut.IsSlice", requestID, rowOut.Entity.Name, rowOut.IsSlice)
//
//		if rowOut.IsSlice {
//
//			for _, row := range rowOut.Objects {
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
//			for _, row := range rowOut.AssociationMap {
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
//			for _, row := range rowOut.CompositionMap {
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
//			if err = s.processFieldsExpressions(requestID, rowOut.Entity, rowIn, rowOut, action, mess); err != nil {
//				errors.Append(requestID, err)
//			}
//
//			// Валидация данных
//			if validate && s.validator != nil {
//				if err = s.validator.ValidateObject(requestID, rowOut.Entity, rowOut, mess); err != nil {
//					errors.Append(requestID, err)
//				}
//			}
//
//			// Встроить ошибку
//			if len(*errors) > 0 || mess.HasAnyError() {
//				_log.Debug("ERROR: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), errors)
//
//				if embedError { // Встраиваем ошибки в тело данных
//
//					if mess.HasAnyError() {
//						mesErrors := mess.GetMessages().Errors(outTrace, 3) // Соберем сообщения в набор ошибок
//						errors.AppendErrors(requestID, mesErrors)
//					}
//
//					if err = rowOut.Entity.SetErrorValue(rowOut, errors); err != nil {
//						return err
//					}
//				}
//			} else {
//				_log.Debug("SUCCESS: requestID, rowOut.EntityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))
//			}
//		}
//
//		return nil
//	}
//
//	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowOut.Entity != nil && rowOut != nil && rowOut.Entity == rowOut.Entity {}", []interface{}{s, rowOut.Entity, rowOut}).PrintfError()
//}
