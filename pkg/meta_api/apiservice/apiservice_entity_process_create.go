package apiservice

import (
    "context"
    "fmt"
    "reflect"
    "time"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
    _recover "github.com/romapres2010/meta_api/pkg/common/recover"
)

// processCreate - создание одной строки и всех подчиненных объектов этой строки
func (s *Service) processCreate(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, cascadeUp int, cascadeDown int) (err error) {
    if s != nil && rowIn != nil && rowOut != nil && rowIn.Options != nil {

        tic := time.Now()
        errors := _err.Errors{}

        _log.Debug("START: requestID, EntityName", requestID, rowOut.Entity.Name)

        // Обрабатываем только структуры
        if rowOut.IsSlice {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut.IsSlice {}", []interface{}{s, rowOut}).PrintfError()
        } else {

            //// Обработать FK M:1 - при отрицательном cascadeUp - обрабатываем все уровни без ограничений
            //if len(rowOut.Entity.AssociationMap()) > 0 && cascadeUp != 0 {
            //    //  уровень уменьшаем на 1, 0 - означает только себя
            //    if err = s.processAssociations(ctx, requestID, rowIn, rowOut, action, cascadeUp-1, 0, validate, calculate, s.getAssociation); err != nil {
            //        errors.Append(requestID, err)
            //    }
            //}

            // Обработать FK 1:M - при отрицательном cascadeDown - обрабатываем все уровни без ограничений
            if len(rowOut.Entity.CompositionMap()) > 0 && cascadeDown != 0 {
                //  уровень уменьшаем на 1, 0 - означает только себя
                if err = s.processCompositions(ctx, requestID, rowIn, rowOut, _meta.EXPR_ACTION_NULL, cascadeUp, cascadeDown-1, false, false, s.createComposition); err != nil {
                    errors.Append(requestID, err)
                }
            }

            _log.Debug("END: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), len(errors))
            _, err = s.processErrors(requestID, rowOut, errors, rowOut.Options.Global.EmbedError, "Create - process Composition")
            return err
        }
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowIn != nil && rowOut != nil && rowIn.Options != nil {}", []interface{}{s, rowIn, rowOut}).PrintfError()
}

func (s *Service) createComposition(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, compositionField *_meta.Field, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool) (compositionOutRows *_meta.Object, keyArgs []interface{}, err error) {
    if s != nil && rowIn != nil && compositionField != nil && rowIn.Options != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                compositionOutRows = nil
                keyArgs = nil
                err = _recover.GetRecoverError(r, requestID, "createComposition", rowIn.Entity.Name)
            }
        }()

        _log.Debug("START: requestID, entityName", requestID, rowIn.Entity.Name)

        var optionsRef *_meta.Options
        tic := time.Now()
        reference := compositionField.Reference()
        toEntity := reference.ToEntity()
        toKey := reference.ToKey()
        errors := _err.Errors{}

        _log.Debug("Reference: requestID, entityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, rowIn.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

        // Найдем входной slice composition в исходной строке rowIn
        if compositionInRows, ok := rowIn.CompositionMap[reference]; ok {

            // Обрабатываем только slice
            if !compositionInRows.IsSlice {
                return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if !compositionInRows.IsSlice {}", []interface{}{s, compositionInRows}).PrintfError()
            }

            // Обрабатываем только непустые slice
            if compositionInRowsLen := len(compositionInRows.Objects); compositionInRowsLen > 0 {

                //// Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
                //keyArgs, err = rowIn.ReferenceFieldsValue(reference)
                //if err != nil {
                //    return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Composition '%s' - error get fields value", rowIn.Entity.Name, reference.Name))
                //}

                if optionsRef, err = s.parseQueryOptions(ctx, requestID, rowIn.Options.Key+".composition."+toEntity.Name, toEntity, compositionField, rowIn.Options.QueryOptionsDown, rowIn.Options.Global); err != nil {
                    return nil, nil, err
                }

                // Создадим выходной slice composition под список полей
                if compositionOutRows, err = s.newSliceRestrict(requestID, toEntity, optionsRef, 0, compositionInRowsLen); err != nil {
                    return nil, nil, err
                }

                // Собственно выходной slice, в который будем вставлять
                compositionOutRowsRV := reflect.Indirect(compositionOutRows.RV) // *[]struct{} -> []struct{}

                // Обработаем все строки во входной структуре
                for _, compositionInRow := range compositionInRows.Objects {

                    // Рекурсивно создадим объект и получим указатель на структуру - при сохранении композиции не кешировать
                    compositionOutRow, err := s.persistCreateSingleUnsafe(ctx, requestID, compositionInRow, cascadeUp, cascadeDown, false)
                    // TODO - не работает если одна строка не создана RowIn не прокидывается в выходной файл
                    //compositionOutRow := compositionInRow
                    if err != nil {
                        errors.Append(requestID, err)
                    }

                    // Добавляем в массив объектов - даже если были ошибки
                    if compositionOutRow != nil {
                        compositionOutRows.AppendObject(compositionOutRow)                                   // Добавляем в массив объектов
                        compositionOutRowsRV.Set(reflect.Append(compositionOutRowsRV, compositionOutRow.RV)) // Успешная обработка - вставляем в slice *struct{} TODO - не работает если одна строка не создана RowIn не прокидывается в выходной файл
                    }
                }

                // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
                if compositionOutRows != nil && compositionOutRows.Options.Global.OutFormat == "xml" {
                    xmlName := compositionField.GetXmlNameFromTag(true) // Считаем со ссылочного поля
                    if err = compositionOutRows.SetXmlNameValueSlice(xmlName); err != nil {
                        errors.Append(requestID, err) // накапливаем ошибки
                    }
                }

                if len(errors) > 0 {
                    _log.Debug("ERROR: requestID, entityName, duration", requestID, rowIn.Entity.Name, time.Now().Sub(tic))
                    return nil, nil, errors.Error(requestID, fmt.Sprintf("Entity '%s', Keys [%s], Composition '%s' - create error", rowIn.Entity.Name, rowIn.KeysValueString(), compositionField.Name))
                } else {
                    _log.Debug("SUCCESS: requestID, entityName, duration", requestID, rowIn.Entity.Name, time.Now().Sub(tic))
                    return compositionOutRows, keyArgs, nil
                    //return compositionInRows, keyArgs, nil
                }
            }
        }
        // Данных нет, обрабатывать не чего
        return nil, nil, nil
    }
    return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowIn != nil && compositionField != nil && rowIn.Options != nil {}", []interface{}{s, rowIn, compositionField}).PrintfError()
}
