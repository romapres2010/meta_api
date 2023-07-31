package meta

import (
	"encoding"
	"fmt"
	"math"
	"reflect"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	_recover "github.com/romapres2010/meta_api/pkg/common/recover"
)

// CopyMapToStruct - Копирование map в struct
func (entity *Entity) CopyMapToStruct(fromMapInterface interface{}, toStruct *Object, outFields FieldsMap) (err error) {

	if fromMapInterface != nil && toStruct != nil {
		//https://www.golinuxcloud.com/go-map-to-struct/

		var fromMap map[string]interface{}
		var ok bool
		var restrict = outFields != nil && len(outFields) > 0

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "CopyMapToStruct", entity.Name)
			}
		}()

		// На вход получаем map[string]interface{} или *map[string]interface{}
		if reflect.TypeOf(fromMapInterface).Kind() != reflect.Ptr {
			//fromMapInterface = reflect.Indirect(reflect.ValueOf(fromMapInterface)).Interface()
			fromMap, ok = fromMapInterface.(map[string]interface{})
			if !ok {
				return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "fromMapInterface must to be map[string]interface{}", []interface{}{reflect.TypeOf(fromMapInterface).Kind().String()}).PrintfError()
			}

		} else {
			fromMapPtr, ok := fromMapInterface.(*map[string]interface{})
			if !ok {
				return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "fromMapInterface must to be map[string]interface{}", []interface{}{reflect.TypeOf(fromMapInterface).Kind().String()}).PrintfError()
			}
			fromMap = *fromMapPtr
		}

		// На вход получаем только указатели на struct
		if toStruct.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(toStruct.ReflectValue).Kind() != reflect.Struct {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "toStruct.Value must to be pointer to struct", []interface{}{toStruct.ReflectValue.Kind().String(), reflect.Indirect(toStruct.ReflectValue).Kind()}).PrintfError()
		}

		// Собственно структура
		toRow := reflect.Indirect(toStruct.ReflectValue)

		// Копируем по конкретным именам полей и их индексам
		// TODO - добавить проверку по лишним полям в fromMap
		for _, field := range toStruct.Entity.StructFields() {

			// Ограничить поля определенным списком
			if restrict {
				if _, ok = outFields[field.Name]; !ok {
					continue
				}
			}

			toFieldIndex := field.indexMap[toStruct.StructType]
			if toFieldIndex == nil {
				return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s', Field '%s' - deep struct copy error: destination field index does not exists", entity.Name, field.Name)).PrintfError()
			}

			toField, err := toRow.FieldByIndexErr(toFieldIndex)
			if err != nil {
				return err
			}

			if fromValue, ok := fromMap[field.GetTagName("json", false)]; ok {

				fromReflectValue := reflect.ValueOf(fromValue)

				if fromReflectValue.IsValid() && !fromReflectValue.IsZero() {

					// Обработать Association
					if field.InternalType == FIELD_TYPE_ASSOCIATION {

						// Association оставляем без изменений - их обработает рекурсия
						if _, ok := fromValue.(map[string]interface{}); ok {
							toField.Set(reflect.ValueOf(&fromValue)) // присвоить map[string]interface{} к *interface{}
						} else {
							return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Field '%s' - Association must to be 'map[string]interface{}' type fromFieldType='%s'", entity.Name, field.Name, reflect.TypeOf(fromValue).String())).PrintfError()
						}

					} else if field.InternalType == FIELD_TYPE_COMPOSITION {

						// Composition оставляем без изменений - их обработает рекурсия
						if _, ok := fromValue.([]interface{}); ok {
							toField.Set(reflect.ValueOf(&fromValue)) // присвоить map[string]interface{} к *interface{}
						} else {
							return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Field '%s' - Composition must to be '[]interface{}' type fromFieldType='%s'", entity.Name, field.Name, reflect.TypeOf(fromValue).String())).PrintfError()
						}

					} else {
						// Остальные поля пробуем копировать, кроме системных

						if field.System {
							continue
						}

						if reflect.TypeOf(fromValue).AssignableTo(reflect.TypeOf(toField.Interface())) {

							// Если типы можно присваивать
							toField.Set(fromReflectValue)

						} else if fromReflectValue.Kind() == reflect.Float64 {

							if fromValueFloat, ok := fromValue.(float64); ok { // Из JSON все числа парсятся в float64, попробуем привести к типу

								{ // TODO - добавить обработку pointer, null.Int, null,Float

									// Типы, к которым можно приводить
									switch toField.Kind() {
									case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
										fromValueFloatround := math.Round(fromValueFloat)

										// Если число целое, то можно преобразовать
										if fromValueFloat == fromValueFloatround {
											switch toField.Kind() {
											case reflect.Int:
												toField.Set(reflect.ValueOf(int(fromValueFloatround)))
											case reflect.Int8:
												toField.Set(reflect.ValueOf(int8(fromValueFloatround)))
											case reflect.Int16:
												toField.Set(reflect.ValueOf(int16(fromValueFloatround)))
											case reflect.Int32:
												toField.Set(reflect.ValueOf(int32(fromValueFloatround)))
											case reflect.Int64:
												toField.Set(reflect.ValueOf(int64(fromValueFloatround)))
											}
										} else {
											// Дробное число
											return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Field '%s' - unsupported type for deep struct copy fromFieldType='%s', toFieldType='%s', fromFieldValue='%v'", entity.Name, field.Name, reflect.TypeOf(fromReflectValue.Interface()).String(), reflect.TypeOf(toField.Interface()).String(), fromValue)).PrintfError()
										}
										break
									case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
										fromValueFloatround := math.Round(fromValueFloat)

										// Если число целое, то можно преобразовать
										if fromValueFloat > 0 && fromValueFloat == fromValueFloatround {
											switch toField.Kind() {
											case reflect.Uint:
												toField.Set(reflect.ValueOf(uint(fromValueFloatround)))
											case reflect.Uint8:
												toField.Set(reflect.ValueOf(uint8(fromValueFloatround)))
											case reflect.Uint16:
												toField.Set(reflect.ValueOf(uint16(fromValueFloatround)))
											case reflect.Uint32:
												toField.Set(reflect.ValueOf(uint32(fromValueFloatround)))
											case reflect.Uint64:
												toField.Set(reflect.ValueOf(uint64(fromValueFloatround)))
											}
										} else {
											// Дробное число
											return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Field '%s' - unsupported type for deep struct copy fromFieldType='%s', toFieldType='%s', fromFieldValue='%v'", entity.Name, field.Name, reflect.TypeOf(fromReflectValue.Interface()).String(), reflect.TypeOf(toField.Interface()).String(), fromValue)).PrintfError()
										}
										break
									case reflect.Float32:
										toField.Set(reflect.ValueOf(float32(fromValueFloat)))
										break
									default:
										return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Field '%s' - unsupported type for deep struct copy fromFieldType='%s', toFieldType='%s', fromFieldValue='%v'", entity.Name, field.Name, reflect.TypeOf(fromReflectValue.Interface()).String(), reflect.TypeOf(toField.Interface()).String(), fromValue)).PrintfError()
									}
								} // TODO - добавить обработку pointer, null.Int, null,Float

							} else {
								return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if fromValueFloat, ok := fromValue.(float64); ok {}").PrintfError()
							}

						} else {

							// Если на входе строка, которую можно распарсить

							if fromValueString, ok := fromValue.(string); ok {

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
									return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Field '%s' - unsupported type for deep struct copy fromFieldType='%s', toFieldType='%s', fromFieldValue='%v'", entity.Name, field.Name, reflect.TypeOf(fromReflectValue.Interface()).String(), reflect.TypeOf(toField.Interface()).String(), fromValueString)).PrintfError()
								}

								if reflectValuePtrInterfaceTM, ok := toFieldPtrInterface.(encoding.TextUnmarshaler); ok {
									if reflectValuePtrInterfaceTM != nil {
										if reflect.ValueOf(reflectValuePtrInterfaceTM).Kind() == reflect.Ptr && reflect.ValueOf(reflectValuePtrInterfaceTM).IsNil() {
											// пустой указатель в интерфейсе
											return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if reflect.ValueOf(reflectValuePtrInterfaceTM).Kind() == reflect.Ptr && reflect.ValueOf(reflectValuePtrInterfaceTM).IsNil() {}").PrintfError()
										} else {
											// Парсим данные
											err = reflectValuePtrInterfaceTM.UnmarshalText([]byte(fromValueString))
											if err != nil {
												return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Field '%s' - deep struct copy - error UnmarshalText, fromFieldType='%s', toFieldType='%s', fromFieldValue='%v'", entity.Name, field.Name, reflect.TypeOf(fromReflectValue.Interface()).String(), reflect.TypeOf(toField.Interface()).String(), fromValueString)).PrintfError()
											}
										}
									}
								}
							} else {
								return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s', Field '%s' - deep struct copy - incompatible Struct fields type, fromFieldType='%s', toFieldType='%s'", entity.Name, field.Name, reflect.TypeOf(fromReflectValue.Interface()).String(), reflect.TypeOf(toField.Interface()).String())).PrintfError()
							}
						}
					}
				} else {
					// TODO - Если поле обязательно - давать ошибку?
					_log.Debug("Entity field empty value in map: entityName, fieldName", entity.Name, field.Name)
				}
			} else {
				// TODO - Если поле обязательно - давать ошибку?
				_log.Debug("Entity field have not value in map: entityName, fieldName", entity.Name, field.Name)
			}
		}
		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if fromMapInterface != nil && toStruct != nil {}", []interface{}{fromMapInterface, toStruct}).PrintfError()
}
