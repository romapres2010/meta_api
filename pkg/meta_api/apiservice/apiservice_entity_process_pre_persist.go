package apiservice

import (
	"context"
	"fmt"
	"time"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	_meta "github.com/romapres2010/meta_api/pkg/common/meta"
	_recover "github.com/romapres2010/meta_api/pkg/common/recover"
)

// processPrePersist - перед
func (s *Service) processPrePersist(ctx context.Context, requestID uint64, row *_meta.Object, action Action, exprAction _meta.ExprAction, cascadeUp int, cascadeDown int, opt *processOptions) (err error, errors _err.Errors) {
	if s != nil && row != nil {

		tic := time.Now()
		innerErrors := _err.Errors{} // Ошибки вложенных методов

		_log.Debug("START: requestID, row.EntityName", requestID, row.Entity.Name)

		defer func() {
			if innerErrors.HasError() {
				errors.AppendErrors(innerErrors)
			}
		}()

		switch action {
		case PERSIST_ACTION_CREATE, PERSIST_ACTION_UPDATE:
		default:
			return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - 'processPrePersist' incorrect action '%s'", row.Entity.Name, action)), errors
		}

		// Обрабатываем только структуры
		if row.IsSlice {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if row.IsSlice {}", []interface{}{s, row}).PrintfError(), errors
		} else {

			//// Обработать FK M:1 - при отрицательном cascadeUp - обрабатываем все уровни без ограничений
			//if row.Entity.HasAssociations() {
			//	if cascadeUp != 0 {
			//		//  уровень уменьшаем на 1, 0 - означает только себя
			//		localErrors := _err.Errors{} // локальные ошибки вложенного метода
			//		// У Association не должно быть своих Composition
			//		if err, localErrors = s.processAssociations(ctx, requestID, nil, row, action, exprAction, cascadeUp-1, 0, opt, s.prePersistAssociation); err != nil {
			//			errors.Append(requestID, err)
			//		}
			//		innerErrors.AppendErrors(localErrors)
			//	}
			//}

			{ // В режиме UPDATE, если row существует по UK - взять его PK
				if opt.persistUseUK {
					if !opt.isAssociation { // для association не выполняем операций create, update
						if !(errors.HasError() || innerErrors.HasError()) {
							localErrors := _err.Errors{} // локальные ошибки вложенного метода
							if err, localErrors = s.setFromKey(ctx, requestID, row, opt); err != nil {
								errors.Append(requestID, err)
							}
							innerErrors.AppendErrors(localErrors)
						}
					}
				}
			} // В режиме UPDATE, если row существует по UK - взять его PK

			// Обработать FK 1:M - при отрицательном cascadeDown - обрабатываем все уровни без ограничений
			if row.Entity.HasCompositions() {
				if cascadeDown != 0 {
					//  уровень уменьшаем на 1, 0 - означает только себя
					localErrors := _err.Errors{} // локальные ошибки вложенного метода
					if err, localErrors = s.processCompositions(ctx, requestID, nil, row, action, exprAction, cascadeUp, cascadeDown-1, opt, s.prePersistComposition); err != nil {
						errors.Append(requestID, err)
					}
					innerErrors.AppendErrors(localErrors)
				}
			}

			// Вычисляемые поля
			if opt.calculate {
				if !row.Options.Global.SkipCalculation {
					if err = s.processExprs(ctx, requestID, nil, row, exprAction); err != nil {
						errors.Append(requestID, err)
					}
				}
			}

			//{ // В режиме UPDATE, если row существует по UK - взять его PK
			//	if opt.persistUseUK {
			//		if !opt.association { // для association не выполняем операций create, update
			//			if !(errors.HasError() || innerErrors.HasError()) {
			//				localErrors := _err.Errors{} // локальные ошибки вложенного метода
			//				if err, localErrors = s.setFromKey(ctx, requestID, row, nil); err != nil {
			//					errors.Append(requestID, err)
			//				}
			//				innerErrors.AppendErrors(localErrors)
			//			}
			//		}
			//	}
			//} // В режиме UPDATE, если row существует по UK - взять его PK

			// Валидация данных
			if opt.validate {
				if row.Options.Global.Validate && s.validator != nil {
					if err = s.validator.ValidateObject(requestID, row); err != nil {
						errors.Append(requestID, err)
					}
				}
			}

			_log.Debug("END: requestID, rowOut.EntityName, duration, errors", requestID, row.Entity.Name, time.Now().Sub(tic), len(errors))
			err = s.processErrors(requestID, row, errors, row.Options.Global.EmbedError, "Pre Persist")
			return err, errors
		}
	}

	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && row != nil {}", []interface{}{s, row}).PrintfError(), errors
}

func (s *Service) prePersistAssociation(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, associationField *_meta.Field, action Action, exprAction _meta.ExprAction, cascadeUp int, cascadeDown int, opt *processOptions) (associationRow *_meta.Object, keyArgs []interface{}, err error, errors _err.Errors) {
	if s != nil && rowOut != nil && associationField != nil {

		tic := time.Now()
		innerErrors := _err.Errors{} // Ошибки вложенных методов
		reference := associationField.Reference()
		toEntity := reference.ToEntity()
		toKey := reference.ToKey()

		_log.Debug("START: requestID, entityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, rowOut.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

		defer func() {
			if innerErrors.HasError() {
				errors.AppendErrors(innerErrors)
			}
		}()

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				associationRow = nil
				keyArgs = nil
				err = _recover.GetRecoverError(r, requestID, "postMarshalAssociation", rowOut.Entity.Name)
			}
		}()

		// Найдем объект, хранимый в поле
		associationRow = rowOut.GetAssociationUnsafe(associationField)
		if associationRow != nil {

			{ // Рекурсивная обработка каскадно
				localErrors := _err.Errors{} // локальные ошибки вложенного метода
				if err, localErrors = s.processPrePersist(ctx, requestID, associationRow, action, exprAction, cascadeUp, cascadeDown, opt); err != nil {
					errors.Append(requestID, err) // Не встраиваем ошибки - накапливаем
				}
				innerErrors.AppendErrors(localErrors)
			} // Рекурсивная обработка каскадно

			_log.Debug("END: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), len(errors))
			err = s.processErrors(requestID, associationRow, errors, rowOut.Options.Global.EmbedError, "Association Post Marshal")
			return associationRow, keyArgs, err, errors

		} else {
			// Данных нет, обрабатывать не чего
			return nil, nil, nil, errors
		}
	}
	return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowOut != nil  && associationField != nil {}", []interface{}{s, rowOut, associationField}).PrintfError(), errors
}

func (s *Service) prePersistComposition(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, compositionField *_meta.Field, action Action, exprAction _meta.ExprAction, cascadeUp int, cascadeDown int, opt *processOptions) (compositionRows *_meta.Object, keyArgs []interface{}, err error, errors _err.Errors) {
	if s != nil && rowOut != nil && compositionField != nil {

		tic := time.Now()
		innerErrors := _err.Errors{} // Ошибки вложенных методов
		reference := compositionField.Reference()
		toEntity := reference.ToEntity()
		toKey := reference.ToKey()

		_log.Debug("START: requestID, entityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, rowOut.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

		defer func() {
			if innerErrors.HasError() {
				errors.AppendErrors(innerErrors)
			}
		}()

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				compositionRows = nil
				keyArgs = nil
				err = _recover.GetRecoverError(r, requestID, "postMarshalComposition", rowOut.Entity.Name)
			}
		}()

		// Найдем объект, хранимый в поле
		compositionRows = rowOut.GetCompositionUnsafe(compositionField)
		if compositionRows != nil {
			for _, compositionRow := range compositionRows.Objects {

				if compositionRow == nil {
					continue
				}

				rowErrors := _err.Errors{}

				{ // Рекурсивная обработка каскадно
					localErrors := _err.Errors{} // локальные ошибки вложенного метода
					if err, localErrors = s.processPrePersist(ctx, requestID, compositionRow, action, exprAction, cascadeUp, cascadeDown, opt); err != nil {
						rowErrors.Append(requestID, err) // Не встраиваем ошибки - накапливаем
					}
					rowErrors.AppendErrors(localErrors)
				} // Рекурсивная обработка каскадно

				_log.Debug("END: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), len(errors))
				err = s.processErrors(requestID, compositionRow, rowErrors, rowOut.Options.Global.EmbedError, "Composition Post Marshal")
				errors.Append(requestID, err)
				innerErrors.AppendErrors(rowErrors)
			}

			if errors.HasError() {
				_log.Debug("ERROR: requestID, entityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))
				return nil, nil, errors.Error(requestID, fmt.Sprintf("Entity '%s', Keys [%s], Composition '%s' - MarshalEntity error", rowOut.Entity.Name, rowOut.KeysValueString(), compositionField.Name)), errors
			} else {
				_log.Debug("SUCCESS: requestID, entityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))
				return compositionRows, keyArgs, nil, errors
			}

		} else {
			// Данных нет, обрабатывать нечего
			return nil, nil, nil, errors
		}
	}
	return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowOut != nil && compositionField != nil {}", []interface{}{s, rowOut, compositionField}).PrintfError(), errors
}
