package apiservice

import (
    "context"
    "fmt"
    _recover "github.com/romapres2010/meta_api/pkg/common/recover"
    "reflect"
    "time"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
)

// processMarshal - в ходе разбора сообщения marshaling
func (s *Service) processMarshal(ctx context.Context, requestID uint64, row *_meta.Object, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool, useExistRow bool) (err error) {
    if s != nil && row != nil && row.Entity != nil && row.Options != nil {

        tic := time.Now()
        errors := _err.Errors{}

        _log.Debug("START: requestID, row.EntityName", requestID, row.Entity.Name)

        // Обрабатываем только структуры
        if row.IsSlice {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if row.IsSlice {}", []interface{}{s, row}).PrintfError()
        } else {

            { // Если строка существует по PK UK - взять ее, иначе ошибка
                if useExistRow {
                    for _, key := range row.Entity.Keys {
                        if key != nil && (key.Type == _meta.KEY_TYPE_PK || key.Type == _meta.KEY_TYPE_UK) {
                            exists, rowUK, keyArgs, err := s.getByKeyUnsafe(ctx, requestID, row.Entity, row.Options, row, key)
                            if err != nil {
                                errors.Append(requestID, err)
                            } else {
                                if exists {
                                    row.SetFromRV(rowUK.RV) // возьмем найденную строку
                                    break                   // Не проверяем, что по разным PK UK, получены разные строки
                                } else {
                                    // Данных не найдено при заполненном ключе
                                    if !_meta.ArgsAllEmpty(keyArgs) {
                                        errors.Append(requestID, _err.NewTypedTraceEmpty(_err.ERR_API_NO_DATA_FOUND, requestID, row.Entity.Name, key.Name, key.FieldsString(), _meta.ArgsToString("','", keyArgs...)))
                                    }
                                }
                            }
                        }
                    }
                }
            } // Если строка существует по PK UK - взять ее, иначе ошибка

            // Вычисляемые поля
            if calculate {
                if !row.Options.Global.SkipCalculation {
                    if err = s.processFieldsExpressions(requestID, nil, row, action); err != nil {
                        errors.Append(requestID, err)
                    }
                }
            }

            // Обработать FK M:1 - при отрицательном cascadeUp - обрабатываем все уровни без ограничений
            if len(row.Entity.AssociationMap()) > 0 {
                if cascadeUp != 0 {
                    //  уровень уменьшаем на 1, 0 - означает только себя
                    if err = s.processAssociations(ctx, requestID, nil, row, action, cascadeUp-1, cascadeDown, validate, calculate, s.marshalAssociation); err != nil {
                        errors.Append(requestID, err)
                    }
                } else {
                    // Если разбираем не на всю глубину, то нужно очистить лишние уровни
                    if err = s.clearAssociations(ctx, requestID, row); err != nil {
                        errors.Append(requestID, err)
                    }
                }

            }

            // Обработать FK 1:M - при отрицательном cascadeDown - обрабатываем все уровни без ограничений
            if len(row.Entity.CompositionMap()) > 0 {
                if cascadeDown != 0 {
                    //  уровень уменьшаем на 1, 0 - означает только себя
                    if err = s.processCompositions(ctx, requestID, nil, row, action, cascadeUp, cascadeDown-1, validate, calculate, s.marshalComposition); err != nil {
                        errors.Append(requestID, err)
                    }
                } else {
                    // Если разбираем не на всю глубину, то нужно очистить лишние уровни
                    if err = s.clearCompositions(ctx, requestID, row); err != nil {
                        errors.Append(requestID, err)
                    }
                }
            }

            // Валидация данных
            if validate {
                if row.Options.Global.Validate && s.validator != nil {
                    if err = s.validator.ValidateObject(requestID, row); err != nil {
                        errors.Append(requestID, err)
                    }
                }
            }

            _log.Debug("END: requestID, rowOut.EntityName, duration, errors", requestID, row.Entity.Name, time.Now().Sub(tic), len(errors))
            _, err = s.processErrors(requestID, row, errors, row.Options.Global.EmbedError, "Marshal")
            return err

            //if len(errors) > 0 {
            //    _log.Debug("ERROR: requestID, row.EntityName, duration, errors", requestID, row.Entity.Name, time.Now().Sub(tic), errors)
            //
            //    if row.Options.Global.EmbedError { // Встраиваем ошибки в тело данных
            //        if err = row.SetErrorValue(errors); err != nil {
            //            errors.Append(requestID, err)
            //            return errors.Error(requestID, fmt.Sprintf("Entity '%s' - SetErrorValue error", row.Entity.Name))
            //        }
            //    } else {
            //        return errors.Error(requestID, fmt.Sprintf("Entity '%s', Keys [%s] - marshal error", row.Entity.Name, row.KeysValueString()))
            //    }
            //} else {
            //    _log.Debug("SUCCESS: requestID, row.EntityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
            //}
            //
            //return nil
        }
    }

    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && row != nil && row.Entity != nil && row.Options != nil {}", []interface{}{s, row}).PrintfError()
}

func (s *Service) marshalAssociation(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, associationField *_meta.Field, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool) (associationRow *_meta.Object, keyArgs []interface{}, err error) {
    if s != nil && rowOut != nil && rowOut.Entity != nil && associationField != nil && rowOut.Options != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                associationRow = nil
                keyArgs = nil
                err = _recover.GetRecoverError(r, requestID, "marshalAssociation", rowOut.Entity.Name)
            }
        }()

        _log.Debug("START: requestID, entityName", requestID, rowOut.Entity.Name)

        var optionsRef *_meta.Options
        tic := time.Now()
        reference := associationField.Reference()
        toEntity := reference.ToEntity()
        toKey := reference.ToKey()
        errors := _err.Errors{}

        _log.Debug("Reference: requestID, entityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, rowOut.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

        // найдем значение поля, в котором хранятся входные данные, они имеют формат произвольного интерфейса
        associationFieldRV, err := rowOut.FieldRV(associationField)
        if err != nil {
            return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Association field='%s' value by in index", rowOut.Entity.Name, associationField.Name))
        }

        // Проверим, что есть данные для копирования
        if associationFieldRV.IsValid() && !associationFieldRV.IsNil() && !associationFieldRV.IsZero() {

            if optionsRef, err = s.parseQueryOptions(ctx, requestID, rowOut.Options.Key+".association."+toEntity.Name, toEntity, associationField, rowOut.Options.QueryOptionsDown, rowOut.Options.Global); err != nil {
                return nil, nil, err
            }

            //// Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
            //keyArgs, err = rowOut.ReferenceFieldsValue(reference)
            //if err != nil {
            //    return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Association '%s' - error get fields value", rowOut.Entity.Name, reference.Name))
            //}

            // Создадим структуру под список полей
            associationRow, err = s.newRowRestrict(requestID, toEntity, optionsRef)
            if err != nil {
                return nil, nil, err
            }

            { // Два режима работы, либо получаем на вход *struct{}, либо *map[string]interface{}
                if associationFieldRV.Kind() == reflect.Ptr && reflect.Indirect(associationFieldRV).Kind() == reflect.Struct {
                    // TODO - вложенные *struct{} нужно разобрать в Object и выстроить association и composition
                    // Если получили *struct{}, то можем брать ее напрямую - конвертация не нужна
                    associationRow.SetFromRV(associationFieldRV)

                } else {
                    // Ожидаем получить на вход *map[string]interface{} - скопируем только те поля, которые нужные в ответе
                    if empty, err := toEntity.CopyMapToStruct(associationFieldRV.Interface(), associationRow, optionsRef.Fields); err != nil {
                        errors.Append(requestID, err) // накапливаем ошибки
                    } else {
                        if empty {
                            // Пустая map - на выход
                            return nil, nil, nil
                        }
                    }
                }
            } // Два режима работы, либо получаем на вход *struct{}, либо *map[string]interface{}

            { // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
                if associationRow != nil && associationRow.Options.Global.OutFormat == "xml" {
                    xmlName := associationField.GetXmlNameFromTag(true) // Считаем со ссылочного поля
                    if err = associationRow.SetXmlNameValue(xmlName); err != nil {
                        errors.Append(requestID, err) // накапливаем ошибки
                    }
                }
            } // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal

            //{ // Если строка существует по PK UK - взять ее, иначе ошибка
            //	var rowsByKey = make(map[*_meta.Key]*_meta.Object, len(associationRow.Entity.Keys)) // извлеченные строки по всем ключам, они могут не совпадать при ошибке в ключах
            //
            //	// Извлечем PK, UK
            //	for _, key := range associationRow.Entity.Keys {
            //		if key != nil && (key.Type == _meta.KEY_TYPE_PK || key.Type == _meta.KEY_TYPE_UK) {
            //			// TODO - добавить параметр использования cache, без него объекты не будут совпадать
            //			// TODO - ответ из функции происходит быстрее, чем реально помещается в cache - делать задержку или отказаться от проверки через cache
            //			exists, rowByKey, assKeyArgs, err := s.getByKeyUnsafe(ctx, requestID, associationRow.Entity, associationRow.Options, associationRow, key)
            //			if err != nil {
            //				errors.Append(requestID, err)
            //			} else {
            //				if exists {
            //					rowsByKey[key] = rowByKey
            //				} else {
            //					// TODO - добавить параметр для проверки association
            //					if !_meta.ArgsAllEmpty(assKeyArgs) {
            //						// данные не нашли - ошибка
            //						mes := _mes.NewTypedMessage(requestID, _mes.MES_API_NO_DATA_FOUND_ERROR, associationRow.Entity.Name, key.Name, key.FieldsString(), _meta.ArgsToString("','", assKeyArgs...))
            //						mess.AddMessage(&mes)
            //					}
            //				}
            //			}
            //		}
            //	}
            //
            //	// Проверим, совпадают ли объекты, извлеченные через PK, UK
            //	if len(rowsByKey) > 0 {
            //		var object *_meta.Object
            //		var key *_meta.Key
            //
            //		for key, object = range rowsByKey {
            //			for key2, object2 := range rowsByKey {
            //				if key != key2 && object.OrgObject != object2.OrgObject { // Сравниваем оригинальные значения, полученные из cache
            //					mes := _mes.NewTypedMessage(requestID, _mes.MES_API_MISMATCH_VALUE_ON_KEY_ERROR, associationRow.Entity.Name, object.KeyValueString(key), object2.KeyValueString(key2))
            //					mess.AddMessage(&mes)
            //					goto mismatchValueOnKeyError // Достаточно одной ошибки
            //				}
            //			}
            //		}
            //
            //	mismatchValueOnKeyError:
            //
            //		if !mess.HasAnyError() {
            //			associationRow = object // Еси объект существует только в одном экземпляре, то берем его
            //		}
            //	}
            //
            //} // Если строка существует по PK UK - взять ее, иначе ошибка

            { // Рекурсивная обработка каскадно
                if associationRow != nil {
                    if err = s.processMarshal(ctx, requestID, associationRow, action, cascadeUp, cascadeDown, validate, calculate, true); err != nil {
                        errors.Append(requestID, err) // Не встраиваем ошибки - накапливаем
                    }
                }
            } // Рекурсивная обработка каскадно

            _log.Debug("END: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), len(errors))
            _, err = s.processErrors(requestID, associationRow, errors, rowOut.Options.Global.EmbedError, "Association marshal")
            return associationRow, keyArgs, err

            //if len(errors) > 0 {
            //    _log.Debug("ERROR: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), errors)
            //
            //    if rowOut.Options.Global.EmbedError { // Встраиваем ошибки в тело данных
            //        if err = associationRow.SetErrorValue(errors); err != nil {
            //            errors.Append(requestID, err)
            //            return nil, nil, errors.Error(requestID, fmt.Sprintf("Entity '%s' - SetErrorValue error", rowOut.Entity.Name))
            //        }
            //    } else {
            //        return nil, nil, errors.Error(requestID, fmt.Sprintf("Entity '%s', Keys [%s], Association '%s' - marshal error", rowOut.Entity.Name, rowOut.KeysValueString(), associationField.Name))
            //    }
            //} else {
            //    _log.Debug("SUCCESS: requestID, rowOut.EntityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))
            //}
            //
            //return associationRow, keyArgs, nil

        } else {
            // Данных нет, обрабатывать не чего
            return nil, nil, nil
        }
    }
    return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowOut != nil && rowOut.Entity != nil  && associationField != nil && rowOut.Options != nil {}", []interface{}{s, rowOut, associationField}).PrintfError()
}

func (s *Service) marshalComposition(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, compositionField *_meta.Field, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool) (compositionRows *_meta.Object, keyArgs []interface{}, err error) {
    if s != nil && rowOut != nil && rowOut.Entity != nil && compositionField != nil && rowOut.Options != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                compositionRows = nil
                keyArgs = nil
                err = _recover.GetRecoverError(r, requestID, "marshalComposition", rowOut.Entity.Name)
            }
        }()

        _log.Debug("START: requestID, entityName", requestID, rowOut.Entity.Name)

        var optionsRef *_meta.Options
        tic := time.Now()
        reference := compositionField.Reference()
        toEntity := reference.ToEntity()
        toKey := reference.ToKey()
        errors := _err.Errors{}

        _log.Debug("Reference: requestID, entityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, rowOut.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

        // найдем значение поля, в которое поместить структуру
        compositionFieldRV, err := rowOut.FieldRV(compositionField)
        if err != nil {
            return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Composition field='%s' value by in index", rowOut.Entity.Name, compositionField.Name))
        }

        // Извлечем из interface{} -> []map[string]interface{}
        compositionSliceRV := reflect.ValueOf(compositionFieldRV.Interface())

        // Если исходных данных нет, то пробросим
        if compositionSliceRV.IsValid() && !compositionSliceRV.IsZero() {

            compositionSliceValueLen := compositionSliceRV.Len()

            //// Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
            //keyArgs, err = rowOut.ReferenceFieldsValue(reference)
            //if err != nil {
            //    return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Composition '%s' - error get fields value", rowOut.Entity.Name, reference.Name))
            //}

            if optionsRef, err = s.parseQueryOptions(ctx, requestID, rowOut.Options.Key+".composition."+toEntity.Name, toEntity, compositionField, rowOut.Options.QueryOptionsDown, rowOut.Options.Global); err != nil {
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

                { // Добавляем в массив объектов - даже если были ошибки
                    if compositionRow != nil {
                        compositionRows.AppendObject(compositionRow)                                // Добавляем в массив объектов
                        compositionRowsRV.Set(reflect.Append(compositionRowsRV, compositionRow.RV)) // Успешная обработка - вставляем в slice *struct{}
                    }
                } // Добавляем в массив объектов - даже если были ошибки

                { // Рекурсивная обработка каскадно
                    if compositionRow != nil {
                        if err = s.processMarshal(ctx, requestID, compositionRow, action, cascadeUp, cascadeDown, validate, calculate, false); err != nil {
                            localErrors.Append(requestID, err) // Не встраиваем ошибки - накапливаем
                        }
                    }
                } // Рекурсивная обработка каскадно

                _log.Debug("END: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), len(errors))
                _, err = s.processErrors(requestID, compositionRow, errors, rowOut.Options.Global.EmbedError, "Composition marshal")
                errors.Append(requestID, err)

                //if len(localErrors) > 0 {
                //    _log.Debug("ERROR: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), localErrors)
                //
                //    if rowOut.Options.Global.EmbedError { // Встраиваем ошибки в тело данных
                //        if err = compositionRow.SetErrorValue(localErrors); err != nil {
                //            errors.Append(requestID, err)
                //            return nil, nil, errors.Error(requestID, fmt.Sprintf("Entity '%s' - SetErrorValue error", rowOut.Entity.Name))
                //        }
                //    } else {
                //        errors.Append(requestID, localErrors.Error(requestID, fmt.Sprintf("Entity '%s', Keys [%s], Composition '%s' RowIndex '%v' - marshal error", rowOut.Entity.Name, rowOut.KeysValueString(), compositionField.Name, i)))
                //    }
                //} else {
                //    _log.Debug("SUCCESS: requestID, rowOut.EntityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))
                //}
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
                _log.Debug("ERROR: requestID, entityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))
                return nil, nil, errors.Error(requestID, fmt.Sprintf("Entity '%s', Keys [%s], Composition '%s' - marshal error", rowOut.Entity.Name, rowOut.KeysValueString(), compositionField.Name))
            } else {
                _log.Debug("SUCCESS: requestID, entityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))
                return compositionRows, keyArgs, nil
            }

        } else {
            // Данных нет, обрабатывать не чего
            return nil, nil, nil
        }
    }
    return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowOut != nil && rowOut.Entity != nil && compositionField != nil && rowOut.Options != nil {}", []interface{}{s, rowOut, compositionField}).PrintfError()
}
