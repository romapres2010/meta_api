package crudservice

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

// getAssociation извлечь данные в struct - FK 1:M
func (s *Service) getAssociation(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, row *_meta.Object, associationField *_meta.Field, queryOptions storage.QueryOptions, useCache bool, embedError bool, validate bool, outTrace bool, keepRLock bool, cascadeUp int, cascadeDown int) (exists bool, rowAssociation *_meta.Object, keyArgs []interface{}, err error) {
    if s != nil && s.storage != nil && entity != nil && row != nil && associationField != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                err = _recover.GetRecoverError(r, requestID, "getAssociation", entity.Name)
            }
        }()

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        tic := time.Now()
        options := &Options{}

        // На вход получаем только указатели на struct
        if row.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(row.ReflectValue).Kind() != reflect.Struct {
            return false, nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "'rowPtr' must to be pointer to struct", []interface{}{row.ReflectValue.Kind().String(), reflect.Indirect(row.ReflectValue).Kind()}).PrintfError()
        }

        reference := associationField.Reference()
        toEntity := reference.ToEntity()
        toKey := reference.ToKey()

        // Найдем ссылочную сущность и обработаем параметры запроса
        if options, err = s.parseQueryOptionsReference(ctx, requestID, toEntity, associationField, queryOptions); err != nil {
            return false, nil, nil, err
        }

        _log.Debug("Reference: requestID, entityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

        // Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
        keyArgs, err = entity.ReferenceFieldsValue(reference, row)
        if err != nil {
            return false, nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Association '%s' - error get fields value", entity.Name, reference.Name))
        }

        // Найти в cache или считать из внешнего сервиса
        exists, rowAssociation, err = s.getUnsafe(ctx, requestID, txExternalId, options.Entity, options.Fields, options.QueryOptions, useCache, embedError, validate, outTrace, keepRLock, cascadeUp, cascadeDown, toKey, keyArgs...)
        if err != nil {
            return false, nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Association '%s', reference Entity '%s' - ERROR get", entity.Name, associationField.Name, options.Entity.Name)).PrintfError()
        }

        if exists && rowAssociation != nil {
            // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
            xmlName := associationField.GetXmlNameFromTag(true) // Считаем со ссылочного поля
            if err = options.Entity.SetXmlNameValue(rowAssociation, xmlName); err != nil {
                return false, nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Association '%s', reference Entity '%s' - ERROR set XMLName", entity.Name, associationField.Name, options.Entity.Name)).PrintfError()
            }
        }

        _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

        return exists, rowAssociation, keyArgs, nil
    }
    return false, nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storage != nil && entity != nil && row != nil && associationField != nil {}", []interface{}{s, entity, row, associationField}).PrintfError()
}

// processGetAssociation проверить наличие - FK M:1
func (s *Service) processGetAssociation(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, row *_meta.Object, queryOptions storage.QueryOptions, useCache bool, embedError bool, validate bool, outTrace bool, keepRLock bool, cascadeUp int, cascadeDown int, mess *_mes.Messages) (err error) {
    if s != nil && s.storage != nil && entity != nil && row != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                err = _recover.GetRecoverError(r, requestID, "processGetAssociation", entity.Name)
            }
        }()

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        tic := time.Now()

        // На вход получаем только указатели на struct
        if row.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(row.ReflectValue).Kind() != reflect.Struct {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "row.Value must to be pointer to struct", []interface{}{row.ReflectValue.Kind().String(), reflect.Indirect(row.ReflectValue).Kind()}).PrintfError()
        }

        // По всем виртуальным поля
        for _, associationField := range entity.AssociationMap {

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

            // найдем значение поля, в которое поместить структуру
            associationFieldValue, err := entity.FieldValue(associationField, row)
            if err != nil {
                return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Association field='%s' value by in index", entity.Name, associationField.Name))
            }

            // Найдем строку через ссылочное поле associationField
            exists, rowAssociation, keyArgs, err := s.getAssociation(ctx, requestID, txExternalId, entity, row, associationField, queryOptions, useCache, embedError, validate, outTrace, keepRLock, cascadeUp, cascadeDown)
            if err != nil {
                //return _err.WithCauseTyped(_err.ERR_ERROR, requestID, errInner, fmt.Sprintf("Entity '%s', Association ='%s' - ERROR get row", entity.Name, reference.Name))
                return err
            }

            if exists && rowAssociation != nil {
                // приведем структуру к тиму указателя на произвольный интерфейс
                rowRefPtrValue := reflect.ValueOf(&rowAssociation.Value)

                // Если типы можно присваивать
                if reflect.TypeOf(rowRefPtrValue.Interface()).AssignableTo(associationField.ReflectType()) {
                    _log.Debug("Reference Association - Entity FOUND: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

                    associationFieldValue.Set(rowRefPtrValue)
                    row.SetAssociationUnsafe(associationField, rowAssociation) // Сохранить объект как reference на поле

                } else {
                    return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' incompatible Struct type AssociationField='%s' AssociationFieldType='%s', rowRefPtrType='%s'", entity.Name, associationField.Name, associationField.ReflectType().String(), reflect.TypeOf(rowRefPtrValue.Interface()).String())).PrintfError()
                }
            } else {
                _log.Debug("Reference Association - Entity NOT FOUND: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields, keyArgs", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString(), keyArgs)

                // Ссылка обязательная - ошибка
                if reference.Required {
                    mes := _mes.NewTypedMessage(requestID, _mes.MES_CRUD_REFERENCE_DOES_NOT_EXISTS_ERROR, entity.Name, associationField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))
                    mess.AddMessage(&mes)
                } else {
                    // Если все аргументы были пустыми, то нормальная ситуация для опционального ключа
                    if !_meta.ArgsAllEmpty(keyArgs) {
                        mes := _mes.NewTypedMessage(requestID, _mes.MES_CRUD_REFERENCE_DOES_NOT_EXISTS_ERROR, entity.Name, associationField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))
                        mess.AddMessage(&mes)
                    }
                }

                continue
            }
        }

        _log.Debug("SUCCESS - Reference Association: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storage != nil && entity != nil && row != nil {}", []interface{}{s, entity, row}).PrintfError()
}
