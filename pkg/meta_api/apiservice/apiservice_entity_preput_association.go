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

func (s *Service) prePutAssociation(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, processOptions *ProcessOptions, row *_meta.Object, associationField *_meta.Field, queryOptions storage.QueryOptions, useCache bool, embedError bool, validate bool, outTrace bool, keepRLock bool, action _meta.ExprAction, cascadeUp int, cascadeDown int) (associationRow *_meta.Object, keyArgs []interface{}, err error) {
	if s != nil && s.storageMap != nil && entity != nil && row != nil && entity == row.Entity && associationField != nil && processOptions != nil {

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				associationRow = nil
				keyArgs = nil
				err = _recover.GetRecoverError(r, requestID, "prePutAssociation", entity.Name)
			}
		}()

		_log.Debug("START: requestID, entityName", requestID, entity.Name)

		var queryOptionsParseRef *QueryOptionsParse
		var processOptionsRef *ProcessOptions
		tic := time.Now()
		reference := associationField.Reference()
		toEntity := reference.ToEntity()
		toKey := reference.ToKey()

		_log.Debug("Reference: requestID, entityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

		// найдем значение поля, в котором хранятся входные данные, они имеют формат произвольного интерфейса
		associationFieldRV, err := row.FieldReflectValue(associationField)
		if err != nil {
			return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Association field='%s' value by in index", entity.Name, associationField.Name))
		}

		// Проверим, что есть данные для копирования
		if associationFieldRV.IsValid() && !associationFieldRV.IsZero() {

			// Найдем ссылочную сущность и обработаем параметры запроса
			if queryOptionsParseRef, processOptionsRef, err = s.parseQueryOptionsReference(ctx, requestID, toEntity, associationField, queryOptions); err != nil {
				return nil, nil, err
			}

			// Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
			keyArgs, err = entity.ReferenceFieldsValue(reference, row)
			if err != nil {
				return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Association '%s' - error get fields value", entity.Name, reference.Name))
			}

			// Создадим структуру под список полей
			associationRow, err = s.newRowRestrict(requestID, toEntity, queryOptionsParseRef.Fields)
			if err != nil {
				return nil, nil, err
			}

			// Скопируем только те поля, которые нужные в ответе
			if err = toEntity.CopyMapToStruct(reflect.Indirect(reflect.Indirect(associationFieldRV)).Interface(), associationRow, queryOptionsParseRef.Fields); err != nil {
				// Если ошибки встраиваем
				if embedError && associationRow != nil {
					localErrors := _err.Errors{}
					localErrors.Append(requestID, err)

					// Встроить ошибки
					if err = associationRow.SetErrorValue(&localErrors); err != nil {
						return nil, nil, err
					}

				} else {
					// Ошибки не встраиваем
					//errors.Append(requestID, err) // накапливаем ошибки
					errLocal := _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("CopyMapToStruct error - Entity '%s', PK['%s'], Association '%s'", entity.Name, _meta.ArgsToString("','", associationRow.PKValue()...), associationField.Name))
					return nil, nil, errLocal
				}
			} else {
				if associationRow != nil {
					// Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
					xmlName := associationField.GetXmlNameFromTag(true) // Считаем со ссылочного поля
					if err = associationRow.SetXmlNameValue(xmlName); err != nil {
						return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Association '%s', reference Entity '%s' - ERROR set XMLName", entity.Name, associationField.Name, queryOptionsParseRef.Entity.Name)).PrintfError()
					}
				}
			}

			{ // Рекурсивная обработка каскадно
				mess := _mes.Messages{}
				localErrors := _err.Errors{}
				// TODO - обработать ошибки от рекурсии
				if err = s.processPrePut(ctx, requestID, txExternalId, queryOptionsParseRef.Entity, processOptionsRef, nil, associationRow, queryOptionsParseRef.QueryOptions, useCache, embedError, validate, outTrace, keepRLock, action, cascadeUp, cascadeDown, &mess, &localErrors); err != nil {
					return nil, nil, err
				}
			} // Рекурсивная обработка каскадно

			_log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

			return associationRow, keyArgs, nil

		} else {
			// Данных нет, обрабатывать не чего
			return nil, nil, nil
		}
	}
	return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && row != nil && entity == row.Entity && associationField != nil && processOptions != nil {}", []interface{}{s, entity, row, associationField, processOptions}).PrintfError()
}

func (s *Service) processPrePutAssociation(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, processOptions *ProcessOptions, row *_meta.Object, queryOptions storage.QueryOptions, useCache bool, embedError bool, validate bool, outTrace bool, keepRLock bool, action _meta.ExprAction, cascadeUp int, cascadeDown int, mess *_mes.Messages) (err error) {
	if s != nil && s.storageMap != nil && entity != nil && row != nil && entity == row.Entity && processOptions != nil {

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, requestID, "processPrePutAssociation", entity.Name)
			}
		}()

		_log.Debug("START: requestID, entityName", requestID, entity.Name)

		tic := time.Now()

		// На вход получаем только указатели на struct
		if row.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(row.ReflectValue).Kind() != reflect.Struct {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "row.Value must to be pointer to struct", []interface{}{row.ReflectValue.Kind().String(), reflect.Indirect(row.ReflectValue).Kind()}).PrintfError()
		}

		// По всем виртуальным поля
		associationMap := entity.AssociationMap()
		for _, associationField := range associationMap {

			reference := associationField.Reference()
			if reference == nil {
				return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s', Association '%s' - empty 'Reference' pointer", entity.Name, reference.Name)).PrintfError()
			}

			toEntity := reference.ToEntity()
			if toEntity == nil {
				return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s', Association '%s' - empty 'toEntity' pointer", entity.Name, reference.Name)).PrintfError()
			}

			toKey := reference.ToKey()
			if toKey == nil {
				return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s', Association '%s' - empty 'toKey' pointer", entity.Name, reference.Name)).PrintfError()
			}

			// проверим, что поле в есть в списке ограничений
			if row.Fields != nil && len(row.Fields) > 0 {
				if _, ok := row.Fields[associationField.Name]; !ok {
					_log.Debug("Reference Association - Skip out by outFields restriction: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
					continue
				} else {
					_log.Debug("Reference Association - PROCESS: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
				}
			}

			// Найдем значение поля, которое содержит не разобранные данные, в него же поместим структуру
			associationFieldRV, err := row.FieldReflectValue(associationField)
			if err != nil {
				return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Association field='%s' value by in index", entity.Name, associationField.Name))
			}

			// Если исходных данных нет, то пробросим
			if !(associationFieldRV.IsValid() && !associationFieldRV.IsZero()) {
				continue
			}

			// Сформируем строку через ссылочное поле associationField
			associationRow, keyArgs, err := s.prePutAssociation(ctx, requestID, txExternalId, entity, processOptions, row, associationField, queryOptions, useCache, embedError, validate, outTrace, keepRLock, action, cascadeUp, cascadeDown)
			if err != nil {
				return err
			}

			if associationRow != nil {
				// приведем структуру к тиму указателя на произвольный интерфейс
				rowRefPtrValue := reflect.ValueOf(associationRow.PtrValue)

				// Если типы можно присваивать
				//if reflect.TypeOf(rowRefPtrValue.Interface()).AssignableTo(associationField.ReflectType()) {
				if reflect.TypeOf(associationRow.PtrValue).AssignableTo(associationField.ReflectType()) {
					_log.Debug("Reference Association - Entity FOUND: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

					associationFieldRV.Set(rowRefPtrValue)
					// Сохранить объект как reference на поле
					if err = row.SetAssociationUnsafe(associationField, associationRow); err != nil {
						return err
					}
					//row.SetAssociationUnsafe(associationField, associationRow) // Сохранить объект как reference на поле
				} else {
					return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' incompatible Struct type AssociationField='%s' AssociationFieldType='%s', rowRefPtrType='%s'", entity.Name, associationField.Name, associationField.ReflectType().String(), reflect.TypeOf(rowRefPtrValue.Interface()).String())).PrintfError()
				}
			} else {
				_log.Debug("Reference Association - Entity NOT FOUND: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields, keyArgs", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString(), keyArgs)

				// Ссылка обязательная - ошибка
				if reference.Required {
					mes := _mes.NewTypedMessage(requestID, _mes.MES_API_REFERENCE_DOES_NOT_EXISTS_ERROR, entity.Name, associationField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))
					mess.AddMessage(&mes)
				} else {
					// Если все аргументы были пустыми, то нормальная ситуация для опционального ключа
					if !_meta.ArgsAllEmpty(keyArgs) {
						mes := _mes.NewTypedMessage(requestID, _mes.MES_API_REFERENCE_DOES_NOT_EXISTS_ERROR, entity.Name, associationField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))
						mess.AddMessage(&mes)
					}
				}

				continue
			}
		}

		_log.Debug("SUCCESS - Reference Association: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && entity != nil && row != nil && entity == row.Entity && processOptions != nil {}", []interface{}{s, entity, row, processOptions}).PrintfError()
}
