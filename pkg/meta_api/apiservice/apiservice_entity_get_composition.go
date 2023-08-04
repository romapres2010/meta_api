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

// getComposition извлечь данные в struct - FK 1:M
func (s *Service) getComposition(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, processOptions *ProcessOptions, row *_meta.Object, compositionField *_meta.Field, queryOptions storage.QueryOptions, useCache bool, embedError bool, validate bool, outTrace bool, keepRLock bool, cascadeUp int, cascadeDown int) (exists bool, compositionRows *_meta.Object, keyArgs []interface{}, err error) {
	if s != nil && s.storageMap != nil && entity != nil && row != nil && entity == row.Entity && compositionField != nil && processOptions != nil {

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				compositionRows = nil
				keyArgs = nil
				err = _recover.GetRecoverError(r, requestID, "getComposition", entity.Name)
			}
		}()

		_log.Debug("START: requestID, entityName", requestID, entity.Name)

		var queryOptionsParseRef *QueryOptionsParse
		var processOptionsRef *ProcessOptions
		tic := time.Now()
		reference := compositionField.Reference()
		toEntity := reference.ToEntity()
		toKey := reference.ToKey()

		_log.Debug("Reference: requestID, entityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

		// Найдем ссылочную сущность и обработаем параметры запроса
		if queryOptionsParseRef, processOptionsRef, err = s.parseQueryOptionsReference(ctx, requestID, toEntity, compositionField, queryOptions); err != nil {
			return false, nil, nil, err
		}

		// Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
		keyArgs, err = entity.ReferenceFieldsValue(reference, row)
		if err != nil {
			return false, nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Composition '%s' - error get fields value", entity.Name, reference.Name))
		}

		// Найти в cache или считать из внешнего сервиса
		exists, compositionRows, err = s.selectUnsafe(ctx, requestID, txExternalId, queryOptionsParseRef.Entity, processOptionsRef, queryOptionsParseRef.Fields, queryOptionsParseRef.QueryOptions, useCache, embedError, validate, outTrace, keepRLock, cascadeUp, cascadeDown, toKey, keyArgs...)
		if err != nil {
			return false, nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition '%s', reference Entity '%s' - ERROR get", entity.Name, compositionField.Name, queryOptionsParseRef.Entity.Name)).PrintfError()
		}

		if exists && compositionRows != nil {

			// Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
			xmlName := compositionField.GetXmlNameFromTag(true) // Считаем со ссылочного поля
			if err = compositionRows.SetXmlNameValueSlice(xmlName); err != nil {
				return false, nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition '%s', reference Entity '%s' - ERROR set XMLName", entity.Name, compositionField.Name, queryOptionsParseRef.Entity.Name)).PrintfError()
			}
		}

		_log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

		return exists, compositionRows, keyArgs, nil
	}
	return false, nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && row != nil && entity == row.Entity && compositionField != nil {} && processOptions != nil", []interface{}{s, entity, row, compositionField, processOptions}).PrintfError()
}

// processGetComposition проверить наличие - FK 1:M
func (s *Service) processGetComposition(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, processOptions *ProcessOptions, row *_meta.Object, queryOptions storage.QueryOptions, useCache bool, embedError bool, validate bool, outTrace bool, keepRLock bool, cascadeUp int, cascadeDown int, mess *_mes.Messages) (err error) {
	if s != nil && s.storageMap != nil && entity != nil && row != nil && entity == row.Entity && processOptions != nil {

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, requestID, "processGetComposition", entity.Name)
			}
		}()

		_log.Debug("START: requestID, entityName", requestID, entity.Name)

		tic := time.Now()

		// На вход получаем только указатели на struct
		if row.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(row.ReflectValue).Kind() != reflect.Struct {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "row.Value must to be pointer to struct", []interface{}{row.ReflectValue.Kind().String(), reflect.Indirect(row.ReflectValue).Kind()}).PrintfError()
		}

		// По всем виртуальным поля
		compositionMap := entity.CompositionMap()
		for _, compositionField := range compositionMap {

			reference := compositionField.Reference()
			if reference == nil {
				return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s', Composition '%s' - empty 'Reference' pointer", entity.Name, reference.Name)).PrintfError()
			}

			toEntity := reference.ToEntity()
			if toEntity == nil {
				return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s', Composition '%s' - empty 'toEntity' pointer", entity.Name, reference.Name)).PrintfError()
			}

			toKey := reference.ToKey()
			if toKey == nil {
				return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s', Composition '%s' - empty 'toKey' pointer", entity.Name, reference.Name)).PrintfError()
			}

			// проверим, что поле в есть в списке ограничений
			if row.Fields != nil && len(row.Fields) > 0 {
				if _, ok := row.Fields[compositionField.Name]; !ok {
					_log.Debug("Reference Composition - Skip out by outFields restriction: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
					continue
				} else {
					_log.Debug("Reference Composition - PROCESS: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
				}
			}

			// найдем значение поля, в которое поместить структуру
			compositionFieldRV, err := row.FieldReflectValue(compositionField)
			if err != nil {
				return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Composition field='%s' value by in index", entity.Name, compositionField.Name))
			}

			// Найдем строку через ссылочное поле compositionField
			exists, compositionRows, keyArgs, err := s.getComposition(ctx, requestID, txExternalId, entity, processOptions, row, compositionField, queryOptions, useCache, embedError, validate, outTrace, keepRLock, cascadeUp, cascadeDown)
			if err != nil {
				return err
			}

			if exists && compositionRows != nil {

				//compositionRowsPtrRV := reflect.ValueOf(&compositionRows.Val) // приведем структуру к тиму указателя на произвольный интерфейс
				compositionRowsPtrRV := reflect.ValueOf(compositionRows.PtrValue) // приведем структуру к тиму указателя на произвольный интерфейс

				// Если типы можно присваивать
				//if reflect.TypeOf(compositionRowsPtrRV.Interface()).AssignableTo(compositionField.ReflectType()) {
				if reflect.TypeOf(compositionRows.PtrValue).AssignableTo(compositionField.ReflectType()) {

					_log.Debug("Reference Composition - Entity FOUND: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

					compositionFieldRV.Set(compositionRowsPtrRV) // Встроим ссылку на slice в структуру

					// Сохранить объект как reference на поле
					if err = row.SetCompositionUnsafe(compositionField, compositionRows); err != nil {
						return err
					}
					//row.SetCompositionUnsafe(compositionField, compositionRows) // Сохранить объект как reference на поле

					{ // Добавить себя в реверсивную ссылку Composition-Association
						if toReference := reference.ToReference(); toReference != nil {

							// Реверсивная reference должна быть типа Association
							if toReference.Type == _meta.REFERENCE_TYPE_ASSOCIATION {

								// toReference.field - поле зеркального данному Composition-Association
								if associationField := toReference.Field(); associationField != nil {

									var rowAssociation *_meta.Object

									// Создать копию объекта без тегов, чтобы исключить рекурсии при выводе в JSON / XML
									// Сформировать выходную структуру - все поля, но без tag
									if rowAssociation, err = s.newRowAllEmptyTag(requestID, entity); err != nil {
										return err
									} else {
										// Скопируем только
										_log.Debug("Deep CopyField Struct - rowAssociation: entityName", entity.Name)
										if err = entity.CopyStruct(row, rowAssociation, row.Fields); err != nil {
											return err
										}
									}

									// По всем строкам Composition проставим ссылку на Association
									for _, rowComposition := range compositionRows.Objects {

										// найдем значение поля, в которое поместить структуру
										associationFieldRV, err := rowComposition.FieldReflectValue(associationField)
										if err != nil {
											return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition ='%s' - FromEntityName '%s', ToReference '%s' ERROR get Association field='%s' value by in index", entity.Name, reference.Name, toEntity.Name, toReference.Name, associationField.Name))
										}

										associationFieldRV.Set(reflect.ValueOf(rowAssociation.PtrValue)) // Встроим ссылку на структуру в структуру
										// Сохранить копию текущей строки как Association на поле
										if err = rowComposition.SetAssociationUnsafe(associationField, rowAssociation); err != nil {
											return err
										}
										//rowComposition.SetAssociationUnsafe(associationField, rowAssociation) // Сохранить копию текущей строки как Association на поле
									}
								} else {
									return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition ='%s' - FromEntityName '%s', ToReference '%s' empty field pointer", entity.Name, reference.Name, toEntity.Name, toReference.Name))
								}
							} else {
								return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition ='%s' - FromEntityName '%s', ToReference '%s' incorrect reference type '%s'", entity.Name, reference.Name, toEntity.Name, toReference.Name, toReference.Type))
							}
						}
					} // Добавить себя в реверсивную ссылку Composition-Association

				} else {
					return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' incompatible Struct type CompositionField='%s' CompositionFieldType='%s', compositionRowsType='%s'", entity.Name, compositionField.Name, compositionField.ReflectType().String(), reflect.TypeOf(compositionRows.PtrValue).String())).PrintfError()
				}
			} else {
				_log.Debug("Reference Composition - Entity NOT FOUND: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields, keyArgs", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString(), keyArgs)

				// Ссылка обязательная - ошибка
				if reference.Required {
					mes := _mes.NewTypedMessage(requestID, _mes.MES_API_REFERENCE_DOES_NOT_EXISTS_ERROR, entity.Name, compositionField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))
					mess.AddMessage(&mes)
					//} else {
					//	// Если все аргументы были пустыми, то нормальная ситуация для опционального ключа
					//	if !_meta.ArgsAllEmpty(keyArgs) {
					//		mes := _mes.NewTypedMessage(requestID, _mes.MES_API_REFERENCE_DOES_NOT_EXISTS_ERROR, entity.Name, compositionField.Name, reference.fieldsString(), toEntity.Name, toKey.Name, toKey.fieldsString(), _meta.ArgsToString("','", keyArgs...))
					//		mess.AddMessage(&mes)
					//	}
				}

				continue
			}
		}

		_log.Debug("SUCCESS - Reference Composition: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && row != nil && entity == row.Entity && processOptions != nil {}", []interface{}{s, entity, row, processOptions}).PrintfError()
}
