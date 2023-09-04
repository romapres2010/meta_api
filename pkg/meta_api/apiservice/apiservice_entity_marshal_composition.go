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
)

func (s *Service) marshalComposition(ctx context.Context, requestID uint64, row *_meta.Object, compositionField *_meta.Field, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool) (compositionRows *_meta.Object, keyArgs []interface{}, err error) {
    if s != nil && row != nil && row.Entity != nil && compositionField != nil && row.Options != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                compositionRows = nil
                keyArgs = nil
                err = _recover.GetRecoverError(r, requestID, "marshalComposition", row.Entity.Name)
            }
        }()

        _log.Debug("START: requestID, entityName", requestID, row.Entity.Name)

        var optionsRef *_meta.Options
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
        compositionSliceRV := reflect.ValueOf(compositionFieldRV.Interface())

        // Если исходных данных нет, то пробросим
        if compositionSliceRV.IsValid() && !compositionSliceRV.IsZero() {

            compositionSliceValueLen := compositionSliceRV.Len()

            // Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
            keyArgs, err = row.ReferenceFieldsValue(reference)
            if err != nil {
                return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Composition '%s' - error get fields value", row.Entity.Name, reference.Name))
            }

            if optionsRef, err = s.parseQueryOptions(ctx, requestID, row.Options.Key+".composition."+toEntity.Name, toEntity, compositionField, row.Options.QueryOptionsDown, row.Options.Global); err != nil {
                return nil, nil, err
            }

            // Создадим slice под список полей
            if compositionRows, err = s.newSliceRestrict(requestID, toEntity, optionsRef, 0, compositionSliceValueLen); err != nil {
                return nil, nil, err
            }

            // Собственно целевой slice, в который будем вставлять
            compositionRowsRV := reflect.Indirect(compositionRows.RV) // *[]struct{} -> []struct{}

            // Обработаем все строки во входной структуре
            for i := 0; i < compositionSliceValueLen; i++ {

                localErrors := _err.Errors{}

                compositionSliceRowRV := compositionSliceRV.Index(i) // текущий элемент slice - map[string]interface{} в виде interface {}

                // Создадим структуру под список полей
                compositionRow, err := s.newRowRestrict(requestID, toEntity, optionsRef)
                if err != nil {
                    return nil, nil, err
                }

                { // Два режима работы, либо получаем на вход *struct{}, либо *map[string]interface{}
                    if compositionSliceRowRV.Kind() == reflect.Ptr && reflect.Indirect(compositionSliceRowRV).Kind() == reflect.Struct {
                        // TODO - вложенные *struct{} нужно разобрать в Object и выстроить association и composition
                        // Если получили *struct{}, то можем брать ее напрямую - конвертация не нужна
                        compositionRow.SetFromRV(compositionSliceRowRV)

                    } else {
                        // Ожидаем получить на вход *map[string]interface{} - скопируем только те поля, которые нужные в ответе
                        if _, err = toEntity.CopyMapToStruct(compositionSliceRowRV.Interface(), compositionRow, optionsRef.Fields); err != nil {
                            localErrors.Append(requestID, err)
                        }
                    }
                } // Два режима работы, либо получаем на вход *struct{}, либо *map[string]interface{}

                { // Добавляем в массив объектов
                    if compositionRow != nil {
                        // Добавляем в массив объектов
                        compositionRows.AppendObject(compositionRow)
                        // Успешная обработка - вставляем в slice *struct{}
                        compositionRowsRV.Set(reflect.Append(compositionRowsRV, compositionRow.RV))
                    }
                } // Добавляем в массив объектов

                { // Рекурсивная обработка каскадно
                    if compositionRow != nil {
                        if err = s.processMarshal(ctx, requestID, compositionRow, action, cascadeUp, cascadeDown, validate, calculate, true, false, false); err != nil {
                            localErrors.Append(requestID, err) // Не встраиваем ошибки - накапливаем
                        }
                    }
                } // Рекурсивная обработка каскадно

                if len(localErrors) > 0 {
                    _log.Debug("ERROR: requestID, row.EntityName, duration, errors", requestID, row.Entity.Name, time.Now().Sub(tic), localErrors)

                    if row.Options.Global.EmbedError { // Встраиваем ошибки в тело данных
                        if err = compositionRow.SetErrorValue(&localErrors); err != nil {
                            errors.Append(requestID, err)
                        }
                    } else {
                        errors.Append(requestID, localErrors.Error(requestID, fmt.Sprintf("Entity '%s', Keys [%s], Сomposition '%s' RowIndex '%v' - marshal error", row.Entity.Name, row.KeysValueString(), compositionField.Name, i)))
                    }
                } else {
                    _log.Debug("SUCCESS: requestID, row.EntityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
                }
            }

            { // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
                if compositionRows != nil && compositionRows.Options.Global.OutFormat == "xml" {
                    xmlName := compositionField.GetXmlNameFromTag(true) // Считаем со ссылочного поля
                    if err = compositionRows.SetXmlNameValueSlice(xmlName); err != nil {
                        errors.Append(requestID, err) // накапливаем ошибки
                    }
                }
            } // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal

            if len(errors) > 0 {
                _log.Debug("ERROR: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
                return nil, nil, errors.Error(requestID, fmt.Sprintf("Entity '%s', Keys [%s], Composition '%s' - marshal error", row.Entity.Name, row.KeysValueString(), compositionField.Name))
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

func (s *Service) processMarshalComposition(ctx context.Context, requestID uint64, row *_meta.Object, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool, mess *_mes.Messages) (err error) {
    if s != nil && s.storageMap != nil && row != nil && row.Entity != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                err = _recover.GetRecoverError(r, requestID, "processMarshalComposition", row.Entity.Name)
            }
        }()

        _log.Debug("START: requestID, entityName", requestID, row.Entity.Name)

        tic := time.Now()
        errors := _err.Errors{}

        // На вход получаем только указатели на struct
        if row.RV.Kind() != reflect.Ptr || reflect.Indirect(row.RV).Kind() != reflect.Struct {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "row.Value must to be pointer to struct", []interface{}{row.RV.Kind().String(), reflect.Indirect(row.RV).Kind()}).PrintfError()
        }

        // По всем виртуальным поля
        compositionMap := row.Entity.CompositionMap()
        for _, compositionField := range compositionMap {

            if err = compositionField.CheckFieldReference(); err != nil {
                errors.Append(requestID, err)
                continue
            }

            reference := compositionField.Reference()
            toEntity := reference.ToEntity()
            toKey := reference.ToKey()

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
                errors.Append(requestID, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Composition field='%s' value by in index", row.Entity.Name, compositionField.Name)))
            }

            // Если исходных данных нет, то пробросим
            if !(compositionFieldRV.IsValid() && !compositionFieldRV.IsZero()) {
                continue
            }

            // Найдем строку через ссылочное поле compositionField
            compositionRows, keyArgs, err := s.marshalComposition(ctx, requestID, row, compositionField, action, cascadeUp, cascadeDown, validate, calculate)
            if err != nil {
                errors.Append(requestID, err)
            } else {

                if compositionRows != nil {

                    // Если типы можно присваивать
                    if reflect.TypeOf(compositionRows.Value).AssignableTo(compositionField.ReflectType()) {

                        _log.Debug("Reference Composition - Entity FOUND: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

                        compositionFieldRV.Set(compositionRows.RV) // Встроим ссылку на slice в структуру

                        // Сохранить объект как reference на поле
                        if err = row.SetCompositionUnsafe(compositionField, compositionRows); err != nil {
                            errors.Append(requestID, err)
                            continue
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
                                            errors.Append(requestID, err)
                                        } else {
                                            _log.Debug("Deep CopyField Struct - rowAssociation: entityName", row.Entity.Name)
                                            if err = row.Entity.CopyObjectStruct(row, rowAssociation, row.Fields); err != nil {
                                                errors.Append(requestID, err)
                                            } else {
                                                // По всем строкам Composition проставим ссылку на Association
                                                for _, rowComposition := range compositionRows.Objects {

                                                    // найдем значение поля, в которое поместить структуру
                                                    associationFieldRV, err := rowComposition.FieldRV(associationField)
                                                    if err != nil {
                                                        errors.Append(requestID, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition ='%s' - FromEntityName '%s', ToReference '%s' ERROR get Association field='%s' value by in index", row.Entity.Name, reference.Name, toEntity.Name, toReference.Name, associationField.Name)))
                                                        continue
                                                    }

                                                    associationFieldRV.Set(rowAssociation.RV) // Встроим ссылку на структуру в структуру

                                                    // Сохранить копию текущей строки как Association на поле
                                                    if err = rowComposition.SetAssociationUnsafe(associationField, rowAssociation); err != nil {
                                                        errors.Append(requestID, err)
                                                        continue
                                                    }
                                                }
                                            }
                                        }
                                    } else {
                                        errors.Append(requestID, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition ='%s' - FromEntityName '%s', ToReference '%s' empty field pointer", row.Entity.Name, reference.Name, toEntity.Name, toReference.Name)))
                                    }
                                } else {
                                    errors.Append(requestID, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition ='%s' - FromEntityName '%s', ToReference '%s' incorrect reference type '%s'", row.Entity.Name, reference.Name, toEntity.Name, toReference.Name, toReference.Type)))
                                }
                            }
                        } // Добавить себя в реверсивную ссылку Composition-Association

                    } else {
                        errors.Append(requestID, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' incompatible Struct type CompositionField='%s' CompositionFieldType='%s', compositionRowsType='%s'", row.Entity.Name, compositionField.Name, compositionField.ReflectType().String(), reflect.TypeOf(compositionRows.Value).String())).PrintfError())
                    }
                } else {
                    _log.Debug("Reference Composition - Entity NOT FOUND: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields, keyArgs", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString(), keyArgs)

                    // Ссылка обязательная - ошибка
                    if reference.Required {
                        mes := _mes.NewTypedMessage(requestID, _mes.MES_API_REFERENCE_DOES_NOT_EXISTS_ERROR, row.Entity.Name, compositionField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))
                        mess.AddMessage(&mes)
                    }
                }
            }
        }

        if len(errors) > 0 {
            _log.Debug("ERROR - Reference Association: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
            return errors.Error(requestID, fmt.Sprintf("Entity '%s', Keys [%s], Composition - marshal error", row.Entity.Name, row.KeysValueString()))
        } else {
            _log.Debug("SUCCESS - Reference Association: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
            return nil
        }
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && row != nil && row.Entity != nil {}", []interface{}{s, row}).PrintfError()
}
