package apiservice

import (
	"context"
	"fmt"
	"time"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	_mes "github.com/romapres2010/meta_api/pkg/common/message"
	_meta "github.com/romapres2010/meta_api/pkg/common/meta"
)

// processPrePut - перед выполнение Put, после разбора marshaling
func (s *Service) processPrePut(ctx context.Context, requestID uint64, row *_meta.Object, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool) (err error) {

	if s != nil && row != nil && row.Entity != nil && row.Options != nil {

		mess := &_mes.Messages{}
		errors := _err.Errors{}
		tic := time.Now()

		_log.Debug("START: requestID, row.EntityName", requestID, row.Entity.Name)
		//_log.Info("START: requestID, row.EntityName, PKValue()", requestID, row.Entity.Name, _meta.ArgsToString("','", row.PKValue()...))

		// Обрабатываем только структуры
		if row.IsSlice {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if row.IsSlice {}", []interface{}{s, row}).PrintfError()
		} else {

			// Вычисляемые поля
			if calculate {
				if err = s.processFieldsExpressions(requestID, nil, row, action, mess); err != nil {
					errors.Append(requestID, err)
				}
			}

			// Обработать FK M:1 - при отрицательном cascadeUp - обрабатываем все уровни без ограничений
			if len(row.Entity.AssociationMap()) > 0 && (cascadeUp > 0 || cascadeUp < 0) {
				//  уровень уменьшаем на 1, 0 - означает только себя
				if err = s.processPrePutAssociation(ctx, requestID, row, action, cascadeUp-1, cascadeDown-1, validate, calculate, mess); err != nil {
					errors.Append(requestID, err)
				}
			}

			// TODO - в композиции сохраняется копия на родителя без тегов - последующие вычисления не подхватываются с
			// Обработать FK 1:M - при отрицательном cascadeDown - обрабатываем все уровни без ограничений
			if len(row.Entity.CompositionMap()) > 0 && (cascadeDown > 0 || cascadeDown < 0) {
				//  уровень уменьшаем на 1, 0 - означает только себя
				if err = s.processPrePutComposition(ctx, requestID, row, action, cascadeUp-1, cascadeDown-1, validate, calculate, mess); err != nil {
					errors.Append(requestID, err)
				}
			}

			//// Вычисляемые поля
			//if calculate {
			//	if err = s.processFieldsExpressions(requestID, nil, row, action, mess); err != nil {
			//		errors.Append(requestID, err)
			//	}
			//}

			// Валидация данных
			if validate && s.validator != nil {
				if err = s.validator.ValidateObject(requestID, row, mess); err != nil {
					errors.Append(requestID, err)
				}
			}

			if len(errors) > 0 || mess.HasAnyError() {
				_log.Debug("ERROR: requestID, row.EntityName, duration, errors", requestID, row.Entity.Name, time.Now().Sub(tic), errors)

				if mess.HasAnyError() {
					mesErrors := mess.GetMessages().Errors(row.Options.Global.OutTrace, 3) // Соберем сообщения в набор ошибок
					errors.AppendErrors(requestID, mesErrors)
				}

				if row.Options.Global.EmbedError { // Встраиваем ошибки в тело данных
					if err = row.SetErrorValue(&errors); err != nil {
						errors.Append(requestID, err)
					}
				} else {
					return errors.Error(requestID, fmt.Sprintf("Process PrePut error - Entity '%s', Keys[%s]", row.Entity.Name, row.KeysValueString()))
				}
			} else {
				_log.Debug("SUCCESS: requestID, row.EntityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
			}

			return nil
		}
	}

	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && row != nil && row.Entity != nil && row.Options != nil {}", []interface{}{s, row}).PrintfError()
}
