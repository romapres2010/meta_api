package meta

import (
	"encoding"
	"fmt"
	"reflect"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	_recover "github.com/romapres2010/meta_api/pkg/common/recover"
)

func (entity *Entity) convertMapToStruct(m map[string]interface{}, s interface{}) error {
	stValue := reflect.ValueOf(s).Elem()
	sType := stValue.Type()
	for i := 0; i < sType.NumField(); i++ {
		field := sType.Field(i)
		if value, ok := m[field.Name]; ok {
			stValue.Field(i).Set(reflect.ValueOf(value))
		}
	}
	return nil
}

// CopyMapToStruct - Копирование map в struct
func (entity *Entity) CopyMapToStruct(fromMapInterface interface{}, toStruct *Object, outFields FieldsMap) (err error) {
	if fromMapInterface != nil && toStruct != nil {

		restrict := outFields != nil && len(outFields) > 0

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "CopyMapToStruct", entity.Name)
			}
		}()

		// На вход получаем map[string]interface{}
		if reflect.TypeOf(fromMapInterface).Kind() != reflect.Map {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "fromMapInterface must to be map[string]interface{}", []interface{}{reflect.TypeOf(fromMapInterface).Kind().String()}).PrintfError()
		}

		fromMap, ok := fromMapInterface.(map[string]interface{})
		if !ok {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "fromMapInterface must to be map[string]interface{}", []interface{}{reflect.TypeOf(fromMapInterface).Kind().String()}).PrintfError()
		}

		// На вход получаем только указатели на struct
		if toStruct.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(toStruct.ReflectValue).Kind() != reflect.Struct {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "toStruct.Value must to be pointer to struct", []interface{}{toStruct.ReflectValue.Kind().String(), reflect.Indirect(toStruct.ReflectValue).Kind()}).PrintfError()
		}

		// Собственно структуры
		toRow := reflect.Indirect(toStruct.ReflectValue)

		// Копируем по конкретным именам полей и их индексам
		for _, field := range toStruct.Entity.StructFields() {

			// Ограничить поля определенным списком
			if restrict {
				if _, ok = outFields[field.Name]; !ok {
					continue
				}
			}

			toFieldIndex := field.indexMap[toStruct.StructType]
			if toFieldIndex == nil {
				return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s', field '%s' - deep struct copy error: destination field index does not exists", entity.Name, field.Name)).PrintfError()
			}

			toField, err := toRow.FieldByIndexErr(toFieldIndex)
			if err != nil {
				return err
			}

			if fromMapValue, ok := fromMap[field.GetTagName("json", false)]; ok {
				reflectValue := reflect.ValueOf(fromMapValue)
				if reflectValue.IsValid() && !reflectValue.IsZero() {
					// Если типы можно присваивать
					if reflect.TypeOf(fromMapValue).AssignableTo(reflect.TypeOf(toField.Interface())) {
						toField.Set(reflectValue)
					} else {
						// Если на входе строка, которую можно распарсить
						if valueString, ok := fromMapValue.(string); ok {

							var toFieldPtr reflect.Value
							var toFieldPtrInterface interface{}

							if toField.Kind() == reflect.Ptr {
								// Если указатель, то создать объект типа, в который будем парсить
								toFieldPtr = reflect.New(toField.Type().Elem())
								toField.Set(toFieldPtr) // TODO - перенести присвоение после успешного парсинга
								toFieldPtrInterface = toFieldPtr.Interface()
							} else if toField.Kind() == reflect.Struct {
								// Если тип структура, то получим указатель для парсинга
								toFieldPtr = toField.Addr()
								toFieldPtrInterface = toFieldPtr.Interface()
							} else {
								// Не поддерживаемый тип
								return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s', field '%s' - unsupported type for deep struct copy error, fromFieldType='%s', toFieldType='%s'", entity.Name, field.Name, reflect.TypeOf(reflectValue.Interface()).String(), reflect.TypeOf(toField.Interface()).String())).PrintfError()
							}

							if reflectValuePtrInterfaseTM, ok := toFieldPtrInterface.(encoding.TextUnmarshaler); ok {
								if reflectValuePtrInterfaseTM != nil {
									if reflect.ValueOf(reflectValuePtrInterfaseTM).Kind() == reflect.Ptr && reflect.ValueOf(reflectValuePtrInterfaseTM).IsNil() {
										// пустой указатель в интерфейсе
										return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if reflect.ValueOf(reflectValuePtrInterfaseTM).Kind() == reflect.Ptr && reflect.ValueOf(reflectValuePtrInterfaseTM).IsNil() {}").PrintfError()
									} else {
										// Парсим данные
										err = reflectValuePtrInterfaseTM.UnmarshalText([]byte(valueString))
										if err != nil {
											return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', field '%s' - deep struct copy - error UnmarshalText, fromFieldType='%s', toFieldType='%s', fromFieldValue='%s'", entity.Name, field.Name, reflect.TypeOf(reflectValue.Interface()).String(), reflect.TypeOf(toField.Interface()).String(), valueString)).PrintfError()
										}
									}
								}
							}
						} else {
							return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s', field '%s' - deep struct copy - incompatible Struct fields type, fromFieldType='%s', toFieldType='%s'", entity.Name, field.Name, reflect.TypeOf(reflectValue.Interface()).String(), reflect.TypeOf(toField.Interface()).String())).PrintfError()
						}
					}
				}
			}
		}
		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if fromMapInterface != nil && toStruct != nil {}", []interface{}{fromMapInterface, toStruct}).PrintfError()
}

// CopyStruct Копирование struct через его указатель по совпадающим полям в структуре
func (entity *Entity) CopyStruct(fromStruct *Object, toStruct *Object, outFields FieldsMap) (err error) {
	if fromStruct != nil && toStruct != nil {

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "CopyStructPtrByFieldName", entity.Name)
			}
		}()

		if entity.Modify.CopyRestrict {
			return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - forbiden to copy", entity.Name)).PrintfError()
		}

		fromPtrValue := fromStruct.ReflectValue
		toPtrValue := toStruct.ReflectValue

		//_log.Debug("fromPtrValue.Kind(), toPtrValue.Kind()", fromPtrValue.Kind(), toPtrValue.Kind())
		// На вход получаем только указатели
		if fromPtrValue.Kind() != reflect.Ptr && toPtrValue.Kind() != reflect.Ptr {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if fromPtrValue.Kind() == reflect.Val && toPtrValue.Kind() == reflect.Val {}", []interface{}{fromPtrValue.Kind().String(), toPtrValue.Kind().String()}).PrintfError()
		}

		// Собственно структуры
		fromRow := reflect.Indirect(fromPtrValue)
		toRow := reflect.Indirect(toPtrValue)
		//_log.Debug("fromRow.Kind(), toRow.Kind()", fromRow.Kind(), toRow.Kind())
		// На вход получаем только указатели на struct
		if fromRow.Kind() != reflect.Struct || toRow.Kind() != reflect.Struct {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if fromRow.Kind() != reflect.Struct || toRow.Kind() != reflect.Struct {}", []interface{}{fromRow.Kind().String(), toRow.Kind().String()}).PrintfError()
		}

		// проверим, совпадают ли типы структур
		//fromRowType := reflect.TypeOf(fromRow.Interface())
		//toRowType := reflect.TypeOf(toRow.Interface())
		fromRowType := fromStruct.StructType
		toRowType := toStruct.StructType
		//_log.Debug("toRowType.Kind(), fromRowType.Kind()", toRowType.Kind(), fromRowType.Kind())

		//if toRowType == fromRowType {
		if fromRowType.AssignableTo(toRowType) {
			//_log.Debug("Structs has the same type. Do not need to copy")
			toRow.Set(fromRow)
		} else {
			//_log.Debug("Structs was different. Need to copy")
			if len(outFields) == 0 {
				// структуры не совпадают делаем копирование по совпадению полей и их типов
				for i := 0; i < toRow.NumField(); i++ {
					toField := toRow.Field(i)
					toFieldName := toRowType.Field(i).Name
					fromField := fromRow.FieldByName(toFieldName)
					if fromField.IsValid() {
						// Если типы можно присваивать
						//if reflect.TypeOf(toField.Interface()) == reflect.TypeOf(fromField.Interface()) { // Если типы точно совпадают
						if reflect.TypeOf(fromField.Interface()).AssignableTo(reflect.TypeOf(toField.Interface())) {
							toField.Set(fromField)
						} else {
							return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s', field '%s' - deep struct copy error: Incompatible Struct fields type, inFieldType='%s', outFieldType='%s'", entity.Name, toFieldName, reflect.TypeOf(fromField.Interface()).String(), reflect.TypeOf(toField.Interface()).String())).PrintfError()
						}
					}
				}
			} else {
				// Копируем по конкретным именам полей и их индексам в структурах
				for _, field := range outFields {

					// Признак, запрета на копирования поля
					if field.Modify.CopyRestrict {
						continue
					}

					// TODO - переключиться на CopyRestrict?
					// поля, которые запрещено извлекать не копируем
					if field.Modify.RetrieveRestrict {
						_log.Debug("field forbidden to copy", field.Name)
						continue
					}
					// TODO - переключиться на CopyRestrict?

					toFieldIndex := field.indexMap[toRowType]
					if toFieldIndex == nil {
						return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s', field '%s' - deep struct copy error: destination field index does not exists", entity.Name, field.Name)).PrintfError()
					}
					toField, errInner := toRow.FieldByIndexErr(toFieldIndex)
					if errInner != nil {
						return errInner
					}

					fromFieldIndex := field.indexMap[fromRowType]
					if fromFieldIndex == nil {
						return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s', field '%s' - deep struct copy error: source field index does not exists", entity.Name, field.Name)).PrintfError()
					}
					fromField, errInner := fromRow.FieldByIndexErr(fromFieldIndex)
					if errInner != nil {
						return errInner
					}

					if fromField.IsValid() {
						// Если типы можно присваивать
						//if reflect.TypeOf(fromField.Interface()).AssignableTo(reflect.TypeOf(toField.Interface())) {
						//if reflect.TypeOf(toField.Interface()) == reflect.TypeOf(fromField.Interface()) { // Если типы точно совпадают
						toField.Set(fromField)
						//} else {
						//	return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s', field '%s' - deep struct copy error: Incompatible Struct fields type, fromFieldType='%s', toFieldType='%s'", entity.Name, field.Name, reflect.TypeOf(fromField.Interface()).String(), reflect.TypeOf(toField.Interface()).String())).PrintfError()
						//}
					}
				}
			}
		}
		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if fromStruct != nil && toStruct != nil {}", []interface{}{fromStruct, toStruct}).PrintfError()
}

// CopySlice Копирование slice через его указатель по совпадающим полям в структуре
func (entity *Entity) CopySlice(fromSlice *Object, toSlice *Object, outFields FieldsMap) (err error) {
	if fromSlice != nil && toSlice != nil {

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "CopySlicePtrByFieldName", entity.Name)
			}
		}()

		if entity.Modify.CopyRestrict {
			return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - forbiden to copy", entity.Name)).PrintfError()
		}

		fromPtrValue := fromSlice.ReflectValue
		toPtrValue := toSlice.ReflectValue
		//_log.Debug("fromPtrValue.Kind(), toPtrValue.Kind()", fromPtrValue.Kind(), toPtrValue.Kind())

		// На вход получаем только указатели на slice
		if fromPtrValue.Kind() != reflect.Ptr && toPtrValue.Kind() != reflect.Ptr {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if fromPtrValue.Kind() == reflect.Val && toPtrValue.Kind() == reflect.Val {}", []interface{}{fromPtrValue.Kind().String(), toPtrValue.Kind().String()}).PrintfError()
		}

		fromRows := reflect.Indirect(fromPtrValue) // Собственно slice с данными входными
		toRows := reflect.Indirect(toPtrValue)     // Собственно slice с данными выходными
		//_log.Debug("fromRows.Kind(), toRows.Kind()", fromRows.Kind(), toRows.Kind())

		// На вход получаем только указатели на slice
		if fromRows.Kind() != reflect.Slice || toRows.Kind() != reflect.Slice {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if fromRows.Kind() != reflect.Slice || toRows.Kind() != reflect.Slice {}", []interface{}{fromRows.Kind().String(), toRows.Kind().String()}).PrintfError()
		}

		// копировать в непустой slice нельзя
		if toRows.Len() > 0 {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if toRows.Len() > 0 {}", []interface{}{toRows.Len()}).PrintfError()
		}

		fromRowType := reflect.TypeOf(fromRows.Interface()).Elem() // тип структуры во входном массиве
		toRowType := reflect.TypeOf(toRows.Interface()).Elem()     // тип структуры в выходном массиве
		//_log.Debug("fromRowType.Kind(), toRowType.Kind()", fromRowType.Kind(), toRowType.Kind())

		// копируем только структуры
		if fromRowType.Kind() != reflect.Struct || toRowType.Kind() != reflect.Struct {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if fromRowType.Kind() != reflect.Struct || toRowType.Kind() != reflect.Struct {}", []interface{}{fromRowType.Kind().String(), toRowType.Kind().String()}).PrintfError()
		}

		//if toRowType == fromRowType {
		if fromRowType.AssignableTo(toRowType) {
			//_log.Debug("Structs has the same type. Do not need to copy")
			toRows.Set(fromRows)
		} else {
			//_log.Debug("Structs was different. Need to copy")
			for i := 0; i < fromRows.Len(); i++ {
				fromRowValuePtr := fromRows.Index(i).Addr() // указатель на текущую структуру
				toRowValuePtr := reflect.New(toRowType)     // новая структура для копирования - указатель

				// Скопируем в новую структуру только те поля, которые нужные в ответе
				if err = entity.CopyStructPtrByFieldName(fromRowValuePtr.Interface(), toRowValuePtr.Interface(), outFields); err != nil {
					return err
				}

				// добавляем в slice структуру из указателя
				toRows.Set(reflect.Append(toRows, reflect.Indirect(toRowValuePtr)))
			}
		}

		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if fromSlice != nil && toSlice != nil {}", []interface{}{fromSlice, toSlice}).PrintfError()
}
