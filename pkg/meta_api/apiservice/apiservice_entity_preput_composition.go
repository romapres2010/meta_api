package apiservice

import (
    "context"
    "fmt"
    "reflect"
    "time"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _mes "github.com/romapres2010/meta_api/pkg/common/message"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
    _recover "github.com/romapres2010/meta_api/pkg/common/recover"

    storage "github.com/romapres2010/meta_api/pkg/meta_api/storageservice"
)

func (s *Service) prePutComposition(ctx context.Context, requestID uint64, row *_meta.Object, compositionField *_meta.Field, queryOptions storage.QueryOptions, action _meta.ExprAction, cascadeUp int, cascadeDown int) (compositionRows *_meta.Object, keyArgs []interface{}, err error) {
    if s != nil && row != nil && row.Entity != nil && compositionField != nil && row.Options != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                compositionRows = nil
                keyArgs = nil
                err = _recover.GetRecoverError(r, requestID, "prePutComposition", row.Entity.Name)
            }
        }()

        _log.Debug("START: requestID, entityName", requestID, row.Entity.Name)

        var queryOptionsParseRef *QueryOptionsParse
        var processOptionsRef *_meta.Options
        tic := time.Now()
        reference := compositionField.Reference()
        toEntity := reference.ToEntity()
        toKey := reference.ToKey()
        errors := _err.Errors{}

        _log.Debug("Reference: requestID, entityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

        // найдем значение поля, в которое поместить структуру
        compositionFieldRV, err := row.FieldRV(compositionField)
        if err != nil {
            return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Composition field='%s' value by in index", row.Entity.Name, compositionField.Name))
        }

        // Извлечем из interface{} -> []map[string]interface{}
        //compositionSliceRV := reflect.ValueOf(reflect.Indirect(compositionFieldRV).Interface())
        compositionSliceRV := reflect.ValueOf(compositionFieldRV.Interface())

        // Если исходных данных нет, то пробросим
        if compositionSliceRV.IsValid() && !compositionSliceRV.IsZero() {

            compositionSliceValueLen := compositionSliceRV.Len()

            // Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
            keyArgs, err = row.ReferenceFieldsValue(reference)
            if err != nil {
                return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Composition '%s' - error get fields value", row.Entity.Name, reference.Name))
            }

            // Найдем ссылочную сущность и обработаем параметры запроса
            if queryOptionsParseRef, processOptionsRef, err = s.parseQueryOptionsReference(ctx, requestID, toEntity, compositionField, queryOptions); err != nil {
                return nil, nil, err
            }

            // Создадим slice под список полей
            if compositionRows, err = s.newSliceRestrict(requestID, toEntity, queryOptionsParseRef.Fields, processOptionsRef, 0, compositionSliceValueLen); err != nil {
                return nil, nil, err
            }

            // Собственно целевой slice, в который будем вставлять
            compositionRowsRV := reflect.Indirect(compositionRows.RV) // *[]struct{} -> []struct{}

            // Обработаем все строки во входной структуре
            for i := 0; i < compositionSliceValueLen; i++ {

                //compositionSliceRowRV := compositionSliceRV.Index(i).Addr() // указатель на текущий элемент массива *map[string]interface{} в виде interface {}
                compositionSliceRowRV := compositionSliceRV.Index(i) // текущий элемент slice - map[string]interface{} в виде interface {}

                // Создадим структуру под список полей
                compositionRow, err := s.newRowRestrict(requestID, toEntity, queryOptionsParseRef.Fields, processOptionsRef)
                if err != nil {
                    return nil, nil, err
                }

                // Скопируем только те поля, которые нужные в ответе
                //if err = toEntity.CopyMapToStruct(reflect.Indirect(reflect.Indirect(compositionSliceRowRV)).Interface(), compositionRow, queryOptionsParseRef.Fields); err != nil {
                if err = toEntity.CopyMapToStruct(compositionSliceRowRV.Interface(), compositionRow, queryOptionsParseRef.Fields); err != nil {

                    if row.Options.EmbedError { // Если ошибки встраиваем

                        localErrors := _err.Errors{}
                        localErrors.Append(requestID, err)

                        // Встроить ошибки
                        if err = compositionRow.SetErrorValue(&localErrors); err != nil {
                            return nil, nil, err
                        }

                        // добавляем в slice структуру из указателя - ошибки встроены
                        //compositionRowsRV.Set(reflect.Append(compositionRowsRV, reflect.Indirect(compositionRow.RV)))
                        compositionRowsRV.Set(reflect.Append(compositionRowsRV, compositionRow.RV))

                    } else {

                        // Не встраиваем ошибки - добавляем информацию для локализации и накапливаем ошибки
                        errLocal := _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("CopyMapToStruct error - Entity '%s', PK['%s'], Composition '%s'", row.Entity.Name, _meta.ArgsToString("','", compositionRow.PKValue()...), compositionField.Name))
                        errors.Append(requestID, errLocal)
                    }

                } else {

                    { // Рекурсивная обработка каскадно
                        mess := _mes.Messages{}
                        localErrors := _err.Errors{}
                        if err = s.processPrePut(ctx, requestID, nil, compositionRow, queryOptionsParseRef.QueryOptions, action, cascadeUp, cascadeDown, &mess, &localErrors); err != nil {
                            //return nil, nil, err
                            if !row.Options.EmbedError {
                                // Не встраиваем ошибки - накапливаем
                                //errLocal := _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("processPrePut error - Entity '%s', PK['%s'], Composition '%s'", row.Entity.Name, _meta.ArgsToString("','", compositionRow.PKValue()...), compositionField.Name))
                                errors.AppendErrors(requestID, localErrors)
                            }
                        }
                    } // Рекурсивная обработка каскадно

                    // Добавляем в массив объектов
                    compositionRows.AppendObject(compositionRow)

                    //// Успешная обработка - копируем в slice структуру (создается физическая новая копия)
                    //compositionRowsRV.Set(reflect.Append(compositionRowsRV, reflect.Indirect(compositionRow.RV)))

                    // Успешная обработка - вставляем в slice *struct{}
                    compositionRowsRV.Set(reflect.Append(compositionRowsRV, compositionRow.RV))
                }
            }

            if compositionRows != nil {
                // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
                xmlName := compositionField.GetXmlNameFromTag(true) // Считаем со ссылочного поля
                if err = compositionRows.SetXmlNameValueSlice(xmlName); err != nil {
                    return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition '%s', reference Entity '%s' - ERROR set XMLName", row.Entity.Name, compositionField.Name, queryOptionsParseRef.Entity.Name)).PrintfError()
                }
            }

            if len(errors) > 0 {
                _log.Debug("ERROR: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
                return nil, nil, errors.Error(requestID, fmt.Sprintf("prePutComposition error - Entity '%s', Composition '%s'", row.Entity.Name, compositionField.Name))
            } else {
                _log.Debug("SUCCESS: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
                return compositionRows, keyArgs, nil
            }

        } else {
            // Данных нет, обрабатывать не чего
            return nil, nil, nil
        }
    }
    return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && row != nil && row.Entity != nil && compositionField != nil && row.Options != nil {}", []interface{}{s, row, compositionField}).PrintfError()
}

func (s *Service) processPrePutComposition(ctx context.Context, requestID uint64, row *_meta.Object, queryOptions storage.QueryOptions, action _meta.ExprAction, cascadeUp int, cascadeDown int, mess *_mes.Messages) (err error) {
    if s != nil && s.storageMap != nil && row != nil && row.Entity != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                err = _recover.GetRecoverError(r, requestID, "processPrePutComposition", row.Entity.Name)
            }
        }()

        _log.Debug("START: requestID, entityName", requestID, row.Entity.Name)
        //_log.Info("START: requestID, entityName, PKValue()", requestID, row.Entity.Name, _meta.ArgsToString("','", row.PKValue()...))

        tic := time.Now()

        // На вход получаем только указатели на struct
        if row.RV.Kind() != reflect.Ptr || reflect.Indirect(row.RV).Kind() != reflect.Struct {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "row.Value must to be pointer to struct", []interface{}{row.RV.Kind().String(), reflect.Indirect(row.RV).Kind()}).PrintfError()
        }

        // По всем виртуальным поля
        compositionMap := row.Entity.CompositionMap()
        for _, compositionField := range compositionMap {

            reference := compositionField.Reference()
            if reference == nil {
                return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s', Composition '%s' - empty 'Reference' pointer", row.Entity.Name, reference.Name)).PrintfError()
            }

            toEntity := reference.ToEntity()
            if toEntity == nil {
                return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s', Composition '%s' - empty 'toEntity' pointer", row.Entity.Name, reference.Name)).PrintfError()
            }

            toKey := reference.ToKey()
            if toKey == nil {
                return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s', Composition '%s' - empty 'toKey' pointer", row.Entity.Name, reference.Name)).PrintfError()
            }

            // проверим, что поле в есть в списке ограничений
            if row.Fields != nil && len(row.Fields) > 0 {
                if _, ok := row.Fields[compositionField.Name]; !ok {
                    _log.Debug("Reference Composition - Skip out by outFields restriction: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
                    continue
                } else {
                    _log.Debug("Reference Composition - PROCESS: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
                }
            }

            // найдем значение поля, в которое поместить структуру
            compositionFieldRV, err := row.FieldRV(compositionField)
            if err != nil {
                return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Composition field='%s' value by in index", row.Entity.Name, compositionField.Name))
            }

            // Если исходных данных нет, то пробросим
            if !(compositionFieldRV.IsValid() && !compositionFieldRV.IsZero()) {
                continue
            }

            // Найдем строку через ссылочное поле compositionField
            compositionRows, keyArgs, err := s.prePutComposition(ctx, requestID, row, compositionField, queryOptions, action, cascadeUp, cascadeDown)
            if err != nil {
                return err
            }

            if compositionRows != nil {

                // Если типы можно присваивать
                if reflect.TypeOf(compositionRows.Value).AssignableTo(compositionField.ReflectType()) {

                    _log.Debug("Reference Composition - Entity FOUND: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

                    compositionFieldRV.Set(compositionRows.RV) // Встроим ссылку на slice в структуру

                    // Сохранить объект как reference на поле
                    if err = row.SetCompositionUnsafe(compositionField, compositionRows); err != nil {
                        return err
                    }

                    { // Добавить себя в реверсивную ссылку Composition-Association
                        if toReference := reference.ToReference(); toReference != nil {

                            // Реверсивная reference должна быть типа Association
                            if toReference.Type == _meta.REFERENCE_TYPE_ASSOCIATION {

                                // toReference.field - поле зеркального данному Composition-Association
                                if associationField := toReference.Field(); associationField != nil {

                                    var rowAssociation *_meta.Object

                                    // Создать копию объекта без тегов, чтобы исключить рекурсии при выводе в JSON / XML
                                    // Сформировать выходную структуру - все поля, но без tag
                                    if rowAssociation, err = s.newRowAllEmptyTag(requestID, row.Entity, row.Options); err != nil {
                                        return err
                                    } else {
                                        // Скопируем только
                                        _log.Debug("Deep CopyField Struct - rowAssociation: entityName", row.Entity.Name)
                                        if err = row.Entity.CopyStruct(row, rowAssociation, row.Fields); err != nil {
                                            return err
                                        }
                                    }

                                    // По всем строкам Composition проставим ссылку на Association
                                    for _, rowComposition := range compositionRows.Objects {

                                        // найдем значение поля, в которое поместить структуру
                                        associationFieldRV, err := rowComposition.FieldRV(associationField)
                                        if err != nil {
                                            return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition ='%s' - FromEntityName '%s', ToReference '%s' ERROR get Association field='%s' value by in index", row.Entity.Name, reference.Name, toEntity.Name, toReference.Name, associationField.Name))
                                        }

                                        associationFieldRV.Set(rowAssociation.RV) // Встроим ссылку на структуру в структуру

                                        // Сохранить копию текущей строки как Association на поле
                                        if err = rowComposition.SetAssociationUnsafe(associationField, rowAssociation); err != nil {
                                            return err
                                        }
                                    }
                                } else {
                                    return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition ='%s' - FromEntityName '%s', ToReference '%s' empty field pointer", row.Entity.Name, reference.Name, toEntity.Name, toReference.Name))
                                }
                            } else {
                                return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition ='%s' - FromEntityName '%s', ToReference '%s' incorrect reference type '%s'", row.Entity.Name, reference.Name, toEntity.Name, toReference.Name, toReference.Type))
                            }
                        }
                    } // Добавить себя в реверсивную ссылку Composition-Association

                } else {
                    return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' incompatible Struct type CompositionField='%s' CompositionFieldType='%s', compositionRowsType='%s'", row.Entity.Name, compositionField.Name, compositionField.ReflectType().String(), reflect.TypeOf(compositionRows.Value).String())).PrintfError()
                }
            } else {
                _log.Debug("Reference Composition - Entity NOT FOUND: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields, keyArgs", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString(), keyArgs)

                // Ссылка обязательная - ошибка
                if reference.Required {
                    mes := _mes.NewTypedMessage(requestID, _mes.MES_API_REFERENCE_DOES_NOT_EXISTS_ERROR, row.Entity.Name, compositionField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))
                    mess.AddMessage(&mes)
                }

                continue
            }
        }

        _log.Debug("SUCCESS - Reference Composition: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))

        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && row != nil && row.Entity != nil {}", []interface{}{s, row}).PrintfError()
}
