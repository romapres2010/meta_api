package apiservice

import (
	"context"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_meta "github.com/romapres2010/meta_api/pkg/common/meta"
)

// setPKFromUK - Если row существует по UK - взять его PK
func (s *Service) setPKFromUK(ctx context.Context, requestID uint64, row *_meta.Object) (err error, errors _err.Errors) {
	if s != nil && row != nil {

		innerErrors := _err.Errors{} // Ошибки вложенных методов

		// Консолидируем все ошибки
		defer func() {
			if innerErrors.HasError() {
				errors.AppendErrors(innerErrors)
			}
		}()

		// TODO - проверить, если PK заполнен, то он в приоритете, и по нему найти UK (должно быть два режима работы через PK или через UK)

		if pkKey := row.PKKey(); pkKey != nil {

			var exists bool
			var rowUK *_meta.Object
			var ukCnt int

			for _, key := range row.Entity.Keys() {
				if key != nil && key.Type == _meta.KEY_TYPE_UK {
					ukCnt++
					localErrors := _err.Errors{} // локальные ошибки вложенного метода
					exists, rowUK, _, err, localErrors = s.getByKeyUnsafe(ctx, requestID, row.Entity, row.Options, row, key)
					innerErrors.AppendErrors(localErrors)
					if err != nil {
						errors.Append(requestID, err)
					} else {
						if exists {
							// Из найденной строки возьмем PK объекта
							// TODO - нужно переписывать все уникальные ключи
							if pkRV, err := rowUK.KeyFieldsRV(pkKey); err != nil {
								errors.Append(requestID, err)
							} else {
								// Скопируем PK к себе
								if err = row.SetKeyFieldsRV(pkKey, pkRV); err != nil {
									errors.Append(requestID, err)
								}
							}
							break
						}
					}
				}
			}

			//// Очистим PK
			//if ukCnt > 0 && !exists {
			//	if err = row.ZeroFieldsRV(pkKey.Fields()); err != nil {
			//		errors.Append(requestID, err)
			//	}
			//	errors.Append(requestID, _err.NewTypedTraceEmpty(_err.ERR_API_NO_DATA_FOUND_ON_KEY, requestID, row.Entity.Name, row.KeysValueString()))
			//}
		}

		err = s.processErrors(requestID, row, errors, row.Options.Global.EmbedError, "setPKFromUK")
		return err, errors
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && row != nil {}", []interface{}{s, row}).PrintfError(), errors
}
