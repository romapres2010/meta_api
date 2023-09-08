package apiservice

//func (s *Service) marshalAssociation(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, associationField *_meta.Field, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool) (associationRow *_meta.Object, keyArgs []interface{}, err error) {
//    if s != nil && rowOut != nil && rowOut.Entity != nil && associationField != nil && rowOut.Options != nil {
//
//        // Функция восстановления после паники в reflect
//        defer func() {
//            r := recover()
//            if r != nil {
//                associationRow = nil
//                keyArgs = nil
//                err = _recover.GetRecoverError(r, requestID, "marshalAssociation", rowOut.Entity.Name)
//            }
//        }()
//
//        _log.Debug("START: requestID, entityName", requestID, rowOut.Entity.Name)
//
//        var optionsRef *_meta.Options
//        tic := time.Now()
//        reference := associationField.Reference()
//        toEntity := reference.ToEntity()
//        toKey := reference.ToKey()
//        errors := _err.Errors{}
//
//        _log.Debug("Reference: requestID, entityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, rowOut.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
//
//        // найдем значение поля, в котором хранятся входные данные, они имеют формат произвольного интерфейса
//        associationFieldRV, err := rowOut.FieldRV(associationField)
//        if err != nil {
//            return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Association field='%s' value by in index", rowOut.Entity.Name, associationField.Name))
//        }
//
//        // Проверим, что есть данные для копирования
//        if associationFieldRV.IsValid() && !associationFieldRV.IsNil() && !associationFieldRV.IsZero() {
//
//            if optionsRef, err = s.parseQueryOptions(ctx, requestID, rowOut.Options.Key+".association."+toEntity.Name, toEntity, associationField, rowOut.Options.QueryOptionsDown, rowOut.Options.Global); err != nil {
//                return nil, nil, err
//            }
//
//            //// Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
//            //keyArgs, err = rowOut.ReferenceFieldsValue(reference)
//            //if err != nil {
//            //    return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Association '%s' - error get fields value", rowOut.Entity.Name, reference.Name))
//            //}
//
//            // Создадим структуру под список полей
//            associationRow, err = s.newRowRestrict(requestID, toEntity, optionsRef)
//            if err != nil {
//                return nil, nil, err
//            }
//
//            { // Два режима работы, либо получаем на вход *struct{}, либо *map[string]interface{}
//                if associationFieldRV.Kind() == reflect.Ptr && reflect.Indirect(associationFieldRV).Kind() == reflect.Struct {
//                    // TODO - вложенные *struct{} нужно разобрать в Object и выстроить association и composition
//                    // Если получили *struct{}, то можем брать ее напрямую - конвертация не нужна
//                    associationRow.SetFromRV(associationFieldRV)
//
//                } else {
//                    // Ожидаем получить на вход *map[string]interface{} - скопируем только те поля, которые нужные в ответе
//                    if empty, err := toEntity.CopyMapToStruct(associationFieldRV.Interface(), associationRow, optionsRef.Fields); err != nil {
//                        errors.Append(requestID, err) // накапливаем ошибки
//                    } else {
//                        if empty {
//                            // Пустая map - на выход
//                            return nil, nil, nil
//                        }
//                    }
//                }
//            } // Два режима работы, либо получаем на вход *struct{}, либо *map[string]interface{}
//
//            { // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
//                if associationRow != nil && associationRow.Options.Global.OutFormat == "xml" {
//                    xmlName := associationField.GetXmlNameFromTag(true) // Считаем со ссылочного поля
//                    if err = associationRow.SetXmlNameValue(xmlName); err != nil {
//                        errors.Append(requestID, err) // накапливаем ошибки
//                    }
//                }
//            } // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
//
//            //{ // Если строка существует по PK UK - взять ее, иначе ошибка
//            //	var rowsByKey = make(map[*_meta.Key]*_meta.Object, len(associationRow.Entity.Keys)) // извлеченные строки по всем ключам, они могут не совпадать при ошибке в ключах
//            //
//            //	// Извлечем PK, UK
//            //	for _, key := range associationRow.Entity.Keys {
//            //		if key != nil && (key.Type == _meta.KEY_TYPE_PK || key.Type == _meta.KEY_TYPE_UK) {
//            //			// TODO - добавить параметр использования cache, без него объекты не будут совпадать
//            //			// TODO - ответ из функции происходит быстрее, чем реально помещается в cache - делать задержку или отказаться от проверки через cache
//            //			exists, rowByKey, assKeyArgs, err := s.getByKeyUnsafe(ctx, requestID, associationRow.Entity, associationRow.Options, associationRow, key)
//            //			if err != nil {
//            //				errors.Append(requestID, err)
//            //			} else {
//            //				if exists {
//            //					rowsByKey[key] = rowByKey
//            //				} else {
//            //					// TODO - добавить параметр для проверки association
//            //					if !_meta.ArgsAllEmpty(assKeyArgs) {
//            //						// данные не нашли - ошибка
//            //						mes := _mes.NewTypedMessage(requestID, _mes.MES_API_NO_DATA_FOUND_ERROR, associationRow.Entity.Name, key.Name, key.FieldsString(), _meta.ArgsToString("','", assKeyArgs...))
//            //						mess.AddMessage(&mes)
//            //					}
//            //				}
//            //			}
//            //		}
//            //	}
//            //
//            //	// Проверим, совпадают ли объекты, извлеченные через PK, UK
//            //	if len(rowsByKey) > 0 {
//            //		var object *_meta.Object
//            //		var key *_meta.Key
//            //
//            //		for key, object = range rowsByKey {
//            //			for key2, object2 := range rowsByKey {
//            //				if key != key2 && object.OrgObject != object2.OrgObject { // Сравниваем оригинальные значения, полученные из cache
//            //					mes := _mes.NewTypedMessage(requestID, _mes.MES_API_MISMATCH_VALUE_ON_KEY_ERROR, associationRow.Entity.Name, object.KeyValueString(key), object2.KeyValueString(key2))
//            //					mess.AddMessage(&mes)
//            //					goto mismatchValueOnKeyError // Достаточно одной ошибки
//            //				}
//            //			}
//            //		}
//            //
//            //	mismatchValueOnKeyError:
//            //
//            //		if !mess.HasAnyError() {
//            //			associationRow = object // Еси объект существует только в одном экземпляре, то берем его
//            //		}
//            //	}
//            //
//            //} // Если строка существует по PK UK - взять ее, иначе ошибка
//
//            { // Рекурсивная обработка каскадно
//                if associationRow != nil {
//                    if err = s.processMarshal(ctx, requestID, associationRow, action, cascadeUp, cascadeDown, validate, calculate, false, false, true); err != nil {
//                        errors.Append(requestID, err) // Не встраиваем ошибки - накапливаем
//                    }
//                }
//            } // Рекурсивная обработка каскадно
//
//            _log.Debug("END: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), len(errors))
//            _, err = s.processErrors(requestID, associationRow, errors, rowOut.Options.Global.EmbedError, "Association marshal")
//            return associationRow, keyArgs, err
//
//            //if len(errors) > 0 {
//            //    _log.Debug("ERROR: requestID, rowOut.EntityName, duration, errors", requestID, rowOut.Entity.Name, time.Now().Sub(tic), errors)
//            //
//            //    if rowOut.Options.Global.EmbedError { // Встраиваем ошибки в тело данных
//            //        if err = associationRow.SetErrorValue(errors); err != nil {
//            //            errors.Append(requestID, err)
//            //            return nil, nil, errors.Error(requestID, fmt.Sprintf("Entity '%s' - SetErrorValue error", rowOut.Entity.Name))
//            //        }
//            //    } else {
//            //        return nil, nil, errors.Error(requestID, fmt.Sprintf("Entity '%s', Keys [%s], Association '%s' - marshal error", rowOut.Entity.Name, rowOut.KeysValueString(), associationField.Name))
//            //    }
//            //} else {
//            //    _log.Debug("SUCCESS: requestID, rowOut.EntityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))
//            //}
//            //
//            //return associationRow, keyArgs, nil
//
//        } else {
//            // Данных нет, обрабатывать не чего
//            return nil, nil, nil
//        }
//    }
//    return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowOut != nil && rowOut.Entity != nil  && associationField != nil && rowOut.Options != nil {}", []interface{}{s, rowOut, associationField}).PrintfError()
//}

//func (s *Service) processMarshalAssociation(ctx context.Context, requestID uint64, row *_meta.Object, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool) (err error) {
//    if s != nil && row != nil && row.Entity != nil && row.Options != nil {
//
//        entity := row.Entity
//
//        // Функция восстановления после паники в reflect
//        defer func() {
//            r := recover()
//            if r != nil {
//                err = _recover.GetRecoverError(r, requestID, "processMarshalAssociation", entity.Name)
//            }
//        }()
//
//        _log.Debug("START: requestID, entityName", requestID, entity.Name)
//
//        tic := time.Now()
//        errors := _err.Errors{}
//
//        // На вход получаем только указатели на struct
//        if row.RV.Kind() != reflect.Ptr || reflect.Indirect(row.RV).Kind() != reflect.Struct {
//            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "row.Value must be pointer to struct", []interface{}{row.RV.String(), reflect.Indirect(row.RV).Kind()}).PrintfError()
//        }
//
//        // По всем виртуальным поля Association
//        associationMap := entity.AssociationMap()
//        for _, associationField := range associationMap {
//
//            if err = associationField.CheckFieldReference(); err != nil {
//                errors.Append(requestID, err)
//                continue
//            }
//
//            reference := associationField.Reference()
//            toEntity := reference.ToEntity()
//            toKey := reference.ToKey()
//
//            // проверим, что поле в есть в списке ограничений
//            if row.Fields != nil && len(row.Fields) > 0 {
//                if _, ok := row.Fields[associationField.Name]; !ok {
//                    _log.Debug("Reference Association - Skip out by outFields restriction: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
//                    continue
//                } else {
//                    _log.Debug("Reference Association - PROCESS: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
//                }
//            }
//
//            // Найдем значение поля, которое содержит не разобранные данные, в него же поместим структуру
//            associationFieldRV, err := row.FieldRV(associationField)
//            if err != nil {
//                errors.Append(requestID, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Association field='%s' value by in index", entity.Name, associationField.Name)))
//                continue
//            }
//
//            if !(associationFieldRV.IsValid()) {
//                continue
//            }
//
//            // Сформируем строку через ссылочное поле associationField
//            associationRow, keyArgs, err := s.marshalAssociation(ctx, requestID, row, associationField, action, cascadeUp, cascadeDown, validate, calculate)
//            if err != nil {
//                errors.Append(requestID, err)
//            } else {
//                if associationRow != nil {
//                    // Если типы можно присваивать
//                    if reflect.TypeOf(associationRow.Value).AssignableTo(associationField.ReflectType()) {
//                        _log.Debug("Reference Association - Entity FOUND: requestID, row.EntityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
//
//                        associationFieldRV.Set(associationRow.RV)
//
//                        // Сохранить объект как reference на поле
//                        if err = row.SetAssociationUnsafe(associationField, associationRow); err != nil {
//                            errors.Append(requestID, err)
//                            continue
//                        }
//                    } else {
//                        errors.Append(requestID, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' incompatible Struct type AssociationField='%s' AssociationFieldType='%s', rowRefPtrType='%s'", entity.Name, associationField.Name, associationFieldRV.String(), associationRow.RV.String())).PrintfError())
//                    }
//                } else {
//                    _log.Debug("Reference Association - Entity NOT FOUND: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields, keyArgs", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString(), keyArgs)
//
//                    associationFieldRV.Set(reflect.Zero(_meta.FIELD_TYPE_ASSOCIATION_RT)) // Очищаем associationFieldRV
//                    delete(row.CompositionMap, reference)                                 // Удаляем из структуры объектов
//
//                    // Ссылка обязательная - ошибка
//                    if reference.Required {
//                        errors.Append(requestID, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' Association '%s'['%s'] - empty or not found - reference entity '%s' key '%s'['%s']=['%s']", entity.Name, associationField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))))
//                    } else {
//                        // Если все аргументы были пустыми, то нормальная ситуация для опционального ключа
//                        if !_meta.ArgsAllEmpty(keyArgs) {
//                            errors.Append(requestID, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' Association '%s'['%s'] - empty or not found - reference entity '%s' key '%s'['%s']=['%s']", entity.Name, associationField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))))
//                        }
//                    }
//                }
//            }
//        }
//
//        if len(errors) > 0 {
//            _log.Debug("ERROR - Reference Association: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
//            return errors.Error(requestID, fmt.Sprintf("Entity '%s', Keys [%s], Associations - marshal error", entity.Name, row.KeysValueString()))
//        } else {
//            _log.Debug("SUCCESS - Reference Association: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))
//            return nil
//        }
//    }
//    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && row != nil && entity != nil && row.Options != nil {}", []interface{}{s, row}).PrintfError()
//}
