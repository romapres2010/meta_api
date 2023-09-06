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

// processGet - обработка одной строки при считывании данных, включая валидацию
//func (s *Service) processGet(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool, mess *_mes.Messages, errors *_err.Errors) (err error) {
func (s *Service) processGet(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool) (err error) {

    if s != nil && rowOut != nil && rowOut.Entity != nil && rowOut.Options != nil {

        tic := time.Now()
        mess := &_mes.Messages{}
        errors := _err.Errors{}

        _log.Debug("START: requestID, EntityName", requestID, rowOut.Entity.Name)

        // Обрабатываем только структуры
        if rowOut.IsSlice {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut.IsSlice {}", []interface{}{s, rowOut}).PrintfError()
        } else {

            // Обработать FK M:1 - при отрицательном cascadeUp - обрабатываем все уровни без ограничений
            if len(rowOut.Entity.AssociationMap()) > 0 && (cascadeUp > 0 || cascadeUp < 0) {
                //  уровень уменьшаем на 1, 0 - означает только себя
                if err = s.processGetAssociation(ctx, requestID, rowOut, cascadeUp-1, 0, mess); err != nil {
                    errors.Append(requestID, err)
                }
            }

            // Обработать FK 1:M - при отрицательном cascadeDown - обрабатываем все уровни без ограничений
            if len(rowOut.Entity.CompositionMap()) > 0 && (cascadeDown > 0 || cascadeDown < 0) {
                //  уровень уменьшаем на 1, 0 - означает только себя
                if err = s.processGetComposition(ctx, requestID, rowOut, 0, cascadeDown-1, mess); err != nil {
                    errors.Append(requestID, err)
                }
            }

            // Вычисляемые поля
            if calculate {
                if !rowOut.Options.Global.SkipCalculation {
                    if err = s.processFieldsExpressions(requestID, rowIn, rowOut, action, mess); err != nil {
                        errors.Append(requestID, err)
                    }
                }
            }

            // TODO - в какой момент вызывать валидацию
            // Валидация данных
            if validate && s.validator != nil {
                if err = s.validator.ValidateObject(requestID, rowOut, mess); err != nil {
                    errors.Append(requestID, err)
                }
            }

            if len(errors) > 0 || mess.HasAnyError() {
                _log.Debug("ERROR: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), errors)

                if mess.HasAnyError() {
                    mesErrors := mess.GetMessages().Errors(rowOut.Options.Global.OutTrace, 3) // Соберем сообщения в набор ошибок
                    errors.AppendErrors(requestID, mesErrors)
                }

                if rowOut.Options.Global.EmbedError { // Встраиваем ошибки в тело данных
                    if err = rowOut.SetErrorValue(&errors); err != nil {
                        errors.Append(requestID, err)
                    }
                } else {
                    return errors.Error(requestID, fmt.Sprintf("Process Get error - Entity '%s', Keys[%s]", rowOut.Entity.Name, rowOut.KeysValueString()))
                }
            } else {
                _log.Debug("SUCCESS: requestID, rowOut.EntityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))
            }
            return nil
        }
    }

    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowOut != nil && rowOut.Entity != nil && rowOut.Options != nil {}", []interface{}{s, rowOut}).PrintfError()
}
