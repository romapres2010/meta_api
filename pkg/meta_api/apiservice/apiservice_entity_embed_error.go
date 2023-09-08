package apiservice

import (
	"context"

	"fmt"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	_meta "github.com/romapres2010/meta_api/pkg/common/meta"
)

// processErrors встроить ошибку
func (s *Service) processErrors(ctx context.Context, requestID uint64, rowIn *_meta.Object, errors _err.Errors, embedError bool, operationNme string) (rowOut *_meta.Object, err error) {
	if s != nil && rowIn != nil {

		// Обрабатываем только структуры
		if rowIn.IsSlice {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowIn.IsSlice {}", []interface{}{s, rowOut}).PrintfError()
		}

		if len(errors) > 0 {
			_log.Debug("ERROR: requestID, entityName, errors", requestID, rowIn.Entity.Name, errors)
			resultErr := errors.Error(requestID, fmt.Sprintf("Entity '%s' - error '%s'", rowIn.Entity.Name, operationNme))

			if !embedError {
				return nil, resultErr // возвращаем обобщенную ошибку
			} else {
				if rowIn != nil {
					// Встраиваем ошибки
					if err = rowIn.SetErrorValue(errors); err != nil {
						errors.Append(requestID, err)
						return nil, errors.Error(requestID, fmt.Sprintf("Entity '%s' - SetErrorValue error", rowIn.Entity.Name))
					}
					return rowIn, nil // возвращаем выходной объект со встроенной ошибкой и обобщенную ошибку
				} else {
					// Встраивать некуда
					_log.Debug("ERROR: requestID, entityName", requestID, rowIn.Entity.Name)
					return nil, resultErr // возвращаем обобщенную ошибку
				}
			}
		} else {
			_log.Debug("SUCCESS: requestID, entityName, duration", requestID, rowIn.Entity.Name)
			return rowIn, nil
		}
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowIn != nil {}", []interface{}{s, rowIn}).PrintfError()
}
