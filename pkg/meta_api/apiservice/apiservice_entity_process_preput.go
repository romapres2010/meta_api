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

// processPrePut - перед выполнение Put, после разбора marshaling
func (s *Service) processPrePut(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, processOptions *ProcessOptions, rowIn *_meta.Object, rowOut *_meta.Object, queryOptions storage.QueryOptions, useCache bool, embedError bool, validate bool, outTrace bool, keepRLock bool, action _meta.ExprAction, cascadeUp int, cascadeDown int, mess *_mes.Messages, errors *_err.Errors) (err error) {

	if s != nil && entity != nil && rowOut != nil && entity == rowOut.Entity && processOptions != nil {

		tic := time.Now()
		//_log.Debug("START: requestID, entityName", requestID, entity.Name)
		_log.Debug("START: requestID, entityName, PKValue()", requestID, entity.Name, _meta.ArgsToString("','", rowOut.PKValue()...))

		// Обрабатываем только структуры
		if rowOut.IsSlice {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut.IsSlice {}", []interface{}{s, entity, rowOut}).PrintfError()
		} else {

			// Обработать FK M:1 - при отрицательном cascadeUp - обрабатываем все уровни без ограничений
			if len(entity.AssociationMap()) > 0 && (cascadeUp > 0 || cascadeUp < 0) {
				//  уровень уменьшаем на 1, 0 - означает только себя
				if err = s.processPrePutAssociation(ctx, requestID, txExternalId, entity, processOptions, rowOut, queryOptions, useCache, embedError, validate, outTrace, keepRLock, action, cascadeUp-1, 0, mess); err != nil {
					errors.Append(requestID, err)
				}
			}

			// Обработать FK 1:M - при отрицательном cascadeDown - обрабатываем все уровни без ограничений
			if len(entity.CompositionMap()) > 0 && (cascadeDown > 0 || cascadeDown < 0) {
				//  уровень уменьшаем на 1, 0 - означает только себя
				if err = s.processComposition(ctx, requestID, txExternalId, entity, processOptions, rowOut, queryOptions, useCache, embedError, validate, outTrace, keepRLock, action, 0, cascadeDown-1, mess); err != nil {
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
				} else {
					return errors.Error(requestID, fmt.Sprintf("processPrePut error - Entity '%s', PK['%s']", entity.Name, _meta.ArgsToString("','", rowOut.PKValue()...)))
				}
			} else {
				_log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
			}
			return nil
		}
	}

	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil && rowOut != nil && entity == rowOut.Entity && processOptions != nil {}", []interface{}{s, entity, rowOut, processOptions}).PrintfError()
}
