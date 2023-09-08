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

// processGet - обработка одной строки при считывании данных, включая валидацию
func (s *Service) processGet(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool) (err error) {
    if s != nil && rowOut != nil && rowOut.Entity != nil && rowOut.Options != nil {

        tic := time.Now()
        errors := _err.Errors{}

        _log.Debug("START: requestID, EntityName", requestID, rowOut.Entity.Name)

        // Обрабатываем только структуры
        if rowOut.IsSlice {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut.IsSlice {}", []interface{}{s, rowOut}).PrintfError()
        } else {

            // Обработать FK M:1 - при отрицательном cascadeUp - обрабатываем все уровни без ограничений
            if len(rowOut.Entity.AssociationMap()) > 0 && cascadeUp != 0 {
                //  уровень уменьшаем на 1, 0 - означает только себя
                if err = s.processAssociations(ctx, requestID, rowIn, rowOut, action, cascadeUp-1, 0, validate, calculate, s.getAssociation); err != nil {
                    errors.Append(requestID, err)
                }
            }

            // Обработать FK 1:M - при отрицательном cascadeDown - обрабатываем все уровни без ограничений
            if len(rowOut.Entity.CompositionMap()) > 0 && cascadeDown != 0 {
                //  уровень уменьшаем на 1, 0 - означает только себя
                if err = s.processCompositions(ctx, requestID, rowIn, rowOut, action, 0, cascadeDown-1, validate, calculate, s.getComposition); err != nil {
                    errors.Append(requestID, err)
                }
            }

            // Вычисляемые поля
            if calculate {
                if !rowOut.Options.Global.SkipCalculation {
                    if err = s.processFieldsExpressions(requestID, rowIn, rowOut, action); err != nil {
                        errors.Append(requestID, err)
                    }
                }
            }

            // Валидация данных
            if validate {
                if rowOut.Options.Global.Validate && s.validator != nil {
                    if err = s.validator.ValidateObject(requestID, rowOut); err != nil {
                        errors.Append(requestID, err)
                    }
                }
            }

            _log.Debug("END: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), len(errors))
            _, err = s.processErrors(requestID, rowOut, errors, rowOut.Options.Global.EmbedError, "Get")
            return err

            //if len(errors) > 0 {
            //    _log.Debug("ERROR: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), errors)
            //
            //    if rowOut.Options.Global.EmbedError { // Встраиваем ошибки в тело данных
            //        if err = rowOut.SetErrorValue(errors); err != nil {
            //            errors.Append(requestID, err)
            //            return errors.Error(requestID, fmt.Sprintf("Entity '%s' - SetErrorValue error", rowOut.Entity.Name))
            //        }
            //    } else {
            //        return errors.Error(requestID, fmt.Sprintf("Process Get error - Entity '%s', Keys[%s]", rowOut.Entity.Name, rowOut.KeysValueString()))
            //    }
            //} else {
            //    _log.Debug("SUCCESS: requestID, rowOut.EntityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))
            //}
            //return nil
        }
    }

    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowOut != nil && rowOut.Entity != nil && rowOut.Options != nil {}", []interface{}{s, rowOut}).PrintfError()
}

// getAssociation извлечь данные в struct - FK 1:M
func (s *Service) getAssociation(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, associationField *_meta.Field, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool) (associationRow *_meta.Object, keyArgs []interface{}, err error) {
    if s != nil && s.storageMap != nil && rowOut != nil && rowOut.Entity != nil && associationField != nil && rowOut.Options != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                associationRow = nil
                keyArgs = nil
                err = _recover.GetRecoverError(r, requestID, "getAssociation", rowOut.Entity.Name)
            }
        }()

        _log.Debug("START: requestID, rowOut.EntityName", requestID, rowOut.Entity.Name)

        var optionsRef *_meta.Options
        tic := time.Now()
        reference := associationField.Reference()
        toEntity := reference.ToEntity()
        toKey := reference.ToKey()
        exists := false

        _log.Debug("Reference: requestID, rowOut.EntityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, rowOut.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

        // Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
        keyArgs, err = rowOut.ReferenceFieldsValue(reference)
        if err != nil {
            return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Association '%s' - error get fields value", rowOut.Entity.Name, reference.Name))
        }

        // По пустому ключу не ищем
        if _meta.ArgsAllEmpty(keyArgs) {
            return nil, nil, nil
        }

        if optionsRef, err = s.parseQueryOptions(ctx, requestID, rowOut.Options.Key+".association."+toEntity.Name, toEntity, associationField, rowOut.Options.QueryOptionsDown, rowOut.Options.Global); err != nil {
            return nil, nil, err
        }

        // Найти в cache или считать из внешнего сервиса
        exists, associationRow, err = s.getUnsafe(ctx, requestID, optionsRef.Entity, optionsRef, cascadeUp, cascadeDown, toKey, keyArgs...)
        if err != nil {
            return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Association '%s', reference Entity '%s' - ERROR get", rowOut.Entity.Name, associationField.Name, optionsRef.Entity.Name)).PrintfError()
        }

        if exists && associationRow != nil && associationRow.Options.Global.OutFormat == "xml" {
            // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
            xmlName := associationField.GetXmlNameFromTag(true) // Считаем со ссылочного поля
            if err = associationRow.SetXmlNameValue(xmlName); err != nil {
                return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Association '%s', reference Entity '%s' - ERROR set XMLName", rowOut.Entity.Name, associationField.Name, optionsRef.Entity.Name)).PrintfError()
            }
        }

        _log.Debug("SUCCESS: requestID, rowOut.EntityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))

        return associationRow, keyArgs, nil
    }
    return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && rowOut != nil && rowOut.Entity != nil && associationField != nil && rowOut.Options != nil {}", []interface{}{s, rowOut, associationField}).PrintfError()
}

// getComposition извлечь данные в struct - FK 1:M
func (s *Service) getComposition(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, compositionField *_meta.Field, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool) (compositionRows *_meta.Object, keyArgs []interface{}, err error) {
    if s != nil && s.storageMap != nil && rowOut != nil && rowOut.Entity != nil && compositionField != nil && rowOut.Options != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                compositionRows = nil
                keyArgs = nil
                err = _recover.GetRecoverError(r, requestID, "getComposition", rowOut.Entity.Name)
            }
        }()

        _log.Debug("START: requestID, entityName", requestID, rowOut.Entity.Name)

        var optionsRef *_meta.Options
        exists := false
        tic := time.Now()
        reference := compositionField.Reference()
        toEntity := reference.ToEntity()
        toKey := reference.ToKey()

        _log.Debug("Reference: requestID, entityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, rowOut.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

        // Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
        keyArgs, err = rowOut.ReferenceFieldsValue(reference)
        if err != nil {
            return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Composition '%s' - error get fields value", rowOut.Entity.Name, reference.Name))
        }

        // По пустому ключу не ищем
        if _meta.ArgsAllEmpty(keyArgs) {
            return nil, nil, nil
        }

        if optionsRef, err = s.parseQueryOptions(ctx, requestID, rowOut.Options.Key+".composition."+toEntity.Name, toEntity, compositionField, rowOut.Options.QueryOptionsDown, rowOut.Options.Global); err != nil {
            return nil, nil, err
        }

        // Найти в cache или считать из внешнего сервиса
        exists, compositionRows, err = s.selectUnsafe(ctx, requestID, optionsRef.Entity, optionsRef, cascadeUp, cascadeDown, toKey, keyArgs...)
        if err != nil {
            return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition '%s', reference Entity '%s' - ERROR get", rowOut.Entity.Name, compositionField.Name, optionsRef.Entity.Name)).PrintfError()
        }

        if exists && compositionRows != nil && compositionRows.Options.Global.OutFormat == "xml" {
            // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
            xmlName := compositionField.GetXmlNameFromTag(true) // Считаем со ссылочного поля
            if err = compositionRows.SetXmlNameValueSlice(xmlName); err != nil {
                return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition '%s', reference Entity '%s' - ERROR set XMLName", rowOut.Entity.Name, compositionField.Name, optionsRef.Entity.Name)).PrintfError()
            }
        }

        _log.Debug("SUCCESS: requestID, entityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))

        return compositionRows, keyArgs, nil
    }
    return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && rowOut != nil && rowOut.Entity != nil && compositionField != nil && rowOut.Options != nil {}", []interface{}{s, rowOut, compositionField}).PrintfError()
}
