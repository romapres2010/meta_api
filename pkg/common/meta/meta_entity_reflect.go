package meta

import (
    "fmt"
    "reflect"

    "encoding/xml"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _recover "github.com/romapres2010/meta_api/pkg/common/recover"
)

// FieldValue - получить в указанной структуре поле по его индексу
func (entity *Entity) FieldValue(field *Field, row *Object) (value reflect.Value, err error) {
    if entity != nil && field != nil && row != nil && entity == row.Entity {

        rowValue := row.ReflectValue
        structValue := reflect.Indirect(rowValue)

        if !rowValue.IsValid() {
            return reflect.Value{}, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - 'row' is not valid", entity.Name)).PrintfError()
        }

        // Функция восстановления после паники в reflect
        defer func() {
            if r := recover(); r != nil {
                err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "FieldValue", entity.Name)
            }
        }()

        // На вход получаем только указатель на struct
        if rowValue.Kind() != reflect.Ptr || structValue.Kind() != reflect.Struct {
            return reflect.Value{}, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "'row.Value' must to be pointer to struct", []interface{}{structValue.Kind()}).PrintfError()
        }

        fieldIndex := field.indexMap[row.StructType] // индекс поля в полученной структуре

        if fieldIndex != nil && len(fieldIndex) != 0 {

            fieldValue, errInner := structValue.FieldByIndexErr(fieldIndex) // значение поля в структуре
            if errInner != nil {
                return reflect.Value{}, errInner
            }

            if fieldValue.IsValid() {
                return fieldValue, nil
            } else {
                return reflect.Value{}, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s', field '%s' - does not exists or not valid, index '%v'", entity.Name, field.Name, fieldIndex)).PrintfError()
            }
        } else {
            return reflect.Value{}, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - index of field '%s' not found", entity.Name, field.Name)).PrintfError()
        }
    }
    return reflect.Value{}, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && field != nil && row != nil && entity == row.Entity {}", []interface{}{entity, field, row}).PrintfError()
}

// FieldsValue - получить в указанной структуре поля по списку
func (entity *Entity) FieldsValue(fields Fields, row *Object) (values []interface{}, err error) {
    if entity != nil && fields != nil && len(fields) > 0 && row != nil && entity == row.Entity {

        if !row.ReflectValue.IsValid() {
            return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - 'row' is not valid", entity.Name)).PrintfError()
        }

        // Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
        for i, field := range fields {
            if field != nil {
                keyArgFieldValue, errInner := entity.FieldValue(field, row)
                if errInner != nil {
                    return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, errInner, fmt.Sprintf("Entity '%s' - ERROR get field '%s' by in index", entity.Name, field.Name)).PrintfError()
                } else {
                    values = append(values, keyArgFieldValue.Interface())
                }
            } else {
                return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - empty field pointer '%v'", entity.Name, i)).PrintfError()
            }
        }

        return values, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && fields != nil && row != nil && len(fields) > 0 && entity == row.Entity {}", []interface{}{entity, fields, row}).PrintfError()
}

// KeyFieldsValue - получить в указанной структуре поля ключа
func (entity *Entity) KeyFieldsValue(key *Key, row *Object) (values []interface{}, err error) {
    if entity != nil && key != nil && row != nil && entity == row.Entity {

        if !row.ReflectValue.IsValid() {
            return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - 'row' is not valid", entity.Name)).PrintfError()
        }

        // Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
        values, err = entity.FieldsValue(key.fields, row)
        if err != nil {
            return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Key '%s' - error get fields value", entity.Name, key.Name))
        }

        return values, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && key != nil && row != nil && entity == row.Entity {}", []interface{}{entity, key, row}).PrintfError()
}

// ReferenceFieldsValue - получить в указанной структуре поля reference
func (entity *Entity) ReferenceFieldsValue(reference *Reference, row *Object) (values []interface{}, err error) {
    if entity != nil && reference != nil && row != nil && entity == row.Entity {

        if !row.ReflectValue.IsValid() {
            return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - 'row' is not valid", entity.Name)).PrintfError()
        }

        // Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
        values, err = entity.FieldsValue(reference.fields, row)
        if err != nil {
            return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Reference '%s' - error get fields value", entity.Name, reference.Name)).PrintfError()
        }

        return values, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && reference != nil && row != nil && entity == row.Entity {}", []interface{}{entity, reference, row}).PrintfError()
}

// SetFieldValue - установить в указанной структуре поле по его индексу
func (entity *Entity) SetFieldValue(field *Field, row *Object, val reflect.Value) (err error) {
    if entity != nil && field != nil && row != nil && entity == row.Entity {

        // Функция восстановления после паники в reflect
        defer func() {
            if r := recover(); r != nil {
                err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "SetFieldValue", entity.Name)
            }
        }()

        if !row.ReflectValue.IsValid() {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s', field '%s' - 'row' is not valid", entity.Name, field.Name)).PrintfError()
        }

        if !val.IsValid() {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s', field '%s' - 'val' is not valid", entity.Name, field.Name)).PrintfError()
        }

        // Функция восстановления после паники в reflect
        defer func() {
            if r := recover(); r != nil {
                err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "SetFieldValue", entity.Name)
            }
        }()

        if value, err := entity.FieldValue(field, row); err != nil {
            return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - ERROR get field '%s' by index", entity.Name, field.Name)).PrintfError()
        } else {
            // TODO - как избавиться от Interface
            if reflect.TypeOf(val.Interface()).AssignableTo(reflect.TypeOf(value.Interface())) {
                value.Set(val)
            } else {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s', field '%s' - Incompatible type, fromFieldType='%s', toFieldType='%s'", entity.Name, field.Name, reflect.TypeOf(val.Interface()).String(), reflect.TypeOf(value.Interface()).String())).PrintfError()
            }
        }

        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && field != nil && row != nil && entity == row.Entity {}", []interface{}{entity, row}).PrintfError()
}

func (entity *Entity) SetXmlNameValue(row *Object, xmlName xml.Name) (err error) {
    if entity != nil && row != nil && entity == row.Entity {

        // Функция восстановления после паники в reflect
        defer func() {
            if r := recover(); r != nil {
                err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "SetXmlNameValue", entity.Name)
            }
        }()

        if !row.ReflectValue.IsValid() {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - 'row' is not valid", entity.Name)).PrintfError()
        }

        if entity.xmlNameField != nil {
            if value, err := entity.FieldValue(entity.xmlNameField, row); err != nil {
                return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - ERROR get field '%s' by index", entity.Name, entity.xmlNameField.Name)).PrintfError()
            } else {
                value.Set(reflect.ValueOf(xmlName))
            }
        } else {
            return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - empty xmlNameField", entity.Name)).PrintfError()
        }
        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && row != nil && entity == row.Entity {}", []interface{}{entity, row}).PrintfError()
}

func (entity *Entity) SetXmlNameValueFromTag(row *Object) (err error) {
    if entity != nil && row != nil && entity == row.Entity {

        if !row.ReflectValue.IsValid() {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - 'row' is not valid", entity.Name)).PrintfError()
        }

        if entity.xmlNameField != nil {
            xmlName := entity.GetXmlNameFromTag(true)
            if err = entity.SetXmlNameValue(row, xmlName); err != nil {
                return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - ERROR set XMLName", entity.Name)).PrintfError()
            }
        }
        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && row != nil && entity == row.Entity {}", []interface{}{entity, row}).PrintfError()
}

func (entity *Entity) SetXmlNameValueSlice(slice *Object, xmlName xml.Name) (err error) {
    if entity != nil && slice != nil && entity == slice.Entity {

        if !slice.ReflectValue.IsValid() {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - 'slice' is not valid", entity.Name)).PrintfError()
        }

        if entity.xmlNameField != nil {

            sliceValue := reflect.Indirect(slice.ReflectValue) // Собственно sliceValue с данными

            // На вход получаем только указатели на slice
            if sliceValue.Kind() != reflect.Slice {
                return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if sliceValue.Kind() != reflect.Slice {}", []interface{}{sliceValue.Kind().String()}).PrintfError()
            }

            for _, row := range slice.Objects {
                if err = entity.SetXmlNameValue(row, xmlName); err != nil {
                    return err
                }
            }

            //for i := 0; i < sliceValue.Len(); i++ {
            //
            //	rowPtrValue := sliceValue.Index(i).Addr() // указатель на текущую структуру
            //	row := slice.NewFromReflectValue(rowPtrValue)
            //
            //	if err = entity.SetXmlNameValue(row, xmlName); err != nil {
            //		return err
            //	}
            //}
        }
        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && slice != nil && entity == slice.Entity {}", []interface{}{entity, slice}).PrintfError()
}

func (entity *Entity) SetXmlNameValueFromTagSlice(slice *Object) (err error) {
    if entity != nil && slice != nil && entity == slice.Entity {

        if !slice.ReflectValue.IsValid() {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - 'row' is not valid", entity.Name)).PrintfError()
        }

        if entity.xmlNameField != nil {

            sliceValue := reflect.Indirect(slice.ReflectValue) // Собственно sliceValue с данными

            // На вход получаем только указатели на slice
            if sliceValue.Kind() != reflect.Slice {
                return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if sliceValue.Kind() != reflect.Slice {}", []interface{}{sliceValue.Kind().String()}).PrintfError()
            }

            xmlName := entity.GetXmlNameFromTag(true)
            if err = entity.SetXmlNameValueSlice(slice, xmlName); err != nil {
                return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - ERROR set XMLName", entity.Name)).PrintfError()
            }

            //for i := 0; i < sliceValue.Len(); i++ {
            //	row := &Object{
            //		StructType: slice.StructType,
            //		fields:     slice.fields,
            //		//Val:        sliceValue.Index(i).Addr(),
            //		Value: sliceValue.Index(i).Addr(),
            //	}
            //	if err = entity.SetXmlNameValue(row, xmlName); err != nil {
            //		return err
            //	}
            //}
        }
        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && slice != nil && entity == slice.Entity {}", []interface{}{entity, slice}).PrintfError()
}

func (entity *Entity) SetErrorValue(row *Object, errors *_err.Errors) (err error) {
    if entity != nil && row != nil && entity == row.Entity {

        // Функция восстановления после паники в reflect
        defer func() {
            if r := recover(); r != nil {
                err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "SetErrorValue", entity.Name)
            }
        }()

        if errors != nil && len(*errors) > 0 {

            if !row.ReflectValue.IsValid() {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - 'row' is not valid", entity.Name)).PrintfError()
            }

            if entity.errorsField != nil { // Поле в которое поместить ошибку

                // найдем значение поля, в которое поместить структуру
                if value, err := entity.FieldValue(entity.errorsField, row); err != nil {
                    return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - ERROR get field '%s' value by in index", entity.Name, entity.errorsField.Name)).PrintfError()
                } else {
                    if value.IsValid() {
                        if value.IsZero() {
                            // Предыдущих ошибок нет
                            value.Set(reflect.ValueOf(errors))
                        } else {

                            valueIndirect := reflect.Indirect(value) // Собственно slice

                            // Дописываем ошибки
                            for _, errValue := range *errors {
                                // добавляем в slice структуру из указателя
                                valueIndirect.Set(reflect.Append(valueIndirect, reflect.ValueOf(errValue)))
                            }
                        }
                    }
                }
            } else {
                return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - empty errorsField", entity.Name)).PrintfError()
            }
        }
        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && row != nil && entity == row.Entity  {}", []interface{}{entity, row}).PrintfError()
}

//
//func (entity *Entity) CacheInvalidValue(row *Object) (invalid bool, err error) {
//	if entity != nil && row != nil {
//
//		if !row.Value.IsValid() {
//			return true, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - 'row' is not valid", entity.Name)).PrintfError()
//		}
//
//		// Функция восстановления после паники в reflect
//		defer func() {
//			if r := recover(); r != nil {
//				err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "CacheInvalidValue", entity.Name)
//			}
//		}()
//
//		if entity.cacheInvalidField != nil {
//			// TODO - вынести в общий блок
//			if entity.mxField != nil {
//				// Определим поле с MX
//				if valueMx, err := entity.FieldValue(entity.mxField, row); err != nil {
//					return true, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - ERROR get field '%s' value by in index", entity.Name, entity.mxField.Name)).PrintfError()
//				} else {
//					valueMx.Addr().MethodByName("RLock").Call(nil)
//					defer valueMx.Addr().MethodByName("RUnlock").Call(nil)
//				}
//			} else {
//				return true, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - empty mxField", entity.Name)).PrintfError()
//			}
//			// TODO - вынести в общий блок
//
//			if value, err := entity.FieldValue(entity.cacheInvalidField, row); err != nil {
//				return true, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - ERROR get field '%s' value by in index", entity.Name, entity.cacheInvalidField.Name)).PrintfError()
//			} else {
//				return value.Bool(), nil
//			}
//		} else {
//			return true, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - empty cacheInvalidField", entity.Name)).PrintfError()
//		}
//	}
//	return true, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && row != nil {}", []interface{}{entity, row}).PrintfError()
//}
//
//func (entity *Entity) SetCacheInvalidValue(row *Object, invalid bool) (err error) {
//	if entity != nil && row != nil {
//
//		if !row.Value.IsValid() {
//			return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - 'row' is not valid", entity.Name)).PrintfError()
//		}
//
//		// Функция восстановления после паники в reflect
//		defer func() {
//			if r := recover(); r != nil {
//				err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "SetCacheInvalidValue", entity.Name)
//			}
//		}()
//
//		if entity.cacheInvalidField != nil {
//			// TODO - вынести в общий блок
//			// Заблокировать значение на время изменения
//			if entity.mxField != nil {
//				// Определим поле с MX
//				if valueMx, err := entity.FieldValue(entity.mxField, row); err != nil {
//					return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - ERROR get field '%s' value by in index", entity.Name, entity.mxField.Name)).PrintfError()
//				} else {
//					valueMx.Addr().MethodByName("Lock").Call(nil)
//					defer valueMx.Addr().MethodByName("Unlock").Call(nil)
//				}
//			} else {
//				return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - empty mxField", entity.Name)).PrintfError()
//			} // Заблокировать значение на время изменения
//			// TODO - вынести в общий блок
//
//			if value, err := entity.FieldValue(entity.cacheInvalidField, row); err != nil {
//				return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - ERROR get field '%s' value by in index", entity.Name, entity.cacheInvalidField.Name)).PrintfError()
//			} else {
//				value.SetBool(invalid)
//			}
//
//		} else {
//			return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - empty cacheInvalidField", entity.Name)).PrintfError()
//		}
//
//		return nil
//	}
//	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && row != nil {}", []interface{}{entity, row}).PrintfError()
//}
