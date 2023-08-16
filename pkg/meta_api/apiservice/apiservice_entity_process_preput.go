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
func (s *Service) processPrePut(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, queryOptions _meta.QueryOptions, action _meta.ExprAction, cascadeUp int, cascadeDown int, mess *_mes.Messages, errors *_err.Errors) (err error) {

    if s != nil && rowOut != nil && rowOut.Entity != nil && rowOut.Options != nil {

        tic := time.Now()
        //_log.Debug("START: requestID, rowOut.EntityName", requestID, rowOut.Entity.Name)
        _log.Debug("START: requestID, rowOut.EntityName, PKValue()", requestID, rowOut.Entity.Name, _meta.ArgsToString("','", rowOut.PKValue()...))

        // Обрабатываем только структуры
        if rowOut.IsSlice {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut.IsSlice {}", []interface{}{s, rowOut}).PrintfError()
        } else {

            // Обработать FK M:1 - при отрицательном cascadeUp - обрабатываем все уровни без ограничений
            if len(rowOut.Entity.AssociationMap()) > 0 && (cascadeUp > 0 || cascadeUp < 0) {
                //  уровень уменьшаем на 1, 0 - означает только себя
                if err = s.processPrePutAssociation(ctx, requestID, rowOut, queryOptions, action, cascadeUp-1, 0, mess); err != nil {
                    errors.Append(requestID, err)
                }
            }

            // Обработать FK 1:M - при отрицательном cascadeDown - обрабатываем все уровни без ограничений
            if len(rowOut.Entity.CompositionMap()) > 0 && (cascadeDown > 0 || cascadeDown < 0) {
                //  уровень уменьшаем на 1, 0 - означает только себя
                if err = s.processPrePutComposition(ctx, requestID, rowOut, queryOptions, action, 0, cascadeDown-1, mess); err != nil {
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
                } else {
                    return errors.Error(requestID, fmt.Sprintf("processPrePut error - Entity '%s', PK['%s']", rowOut.Entity.Name, _meta.ArgsToString("','", rowOut.PKValue()...)))
                }
            } else {
                _log.Debug("SUCCESS: requestID, rowOut.EntityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))
            }
            return nil
        }
    }

    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowOut != nil && rowOut.Entity != nil && rowOut.Options != nil {}", []interface{}{s, rowOut}).PrintfError()
}
