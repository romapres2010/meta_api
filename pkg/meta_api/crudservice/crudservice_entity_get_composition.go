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

// getComposition извлечь данные в struct - FK 1:M
func (s *Service) getComposition(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, row *_meta.Object, compositionField *_meta.Field, queryOptions storage.QueryOptions, useCache bool, embedError bool, validate bool, outTrace bool, keepRLock bool, cascadeUp int, cascadeDown int) (exists bool, rowsComposition *_meta.Object, keyArgs []interface{}, err error) {
    if s != nil && s.storage != nil && entity != nil && row != nil && compositionField != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                err = _recover.GetRecoverError(r, requestID, "getComposition", entity.Name)
            }
        }()

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        tic := time.Now()
        options := &Options{}

        // На вход получаем только указатели на struct
        if row.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(row.ReflectValue).Kind() != reflect.Struct {
            return false, nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "'rowPtr' must to be pointer to struct", []interface{}{row.ReflectValue.Kind().String(), reflect.Indirect(row.ReflectValue).Kind()}).PrintfError()
        }

        reference := compositionField.Reference()
        toEntity := reference.ToEntity()
        toKey := reference.ToKey()

        // Найдем ссылочную сущность и обработаем параметры запроса
        if options, err = s.parseQueryOptionsReference(ctx, requestID, toEntity, compositionField, queryOptions); err != nil {
            return false, nil, nil, err
        }

        _log.Debug("Reference: requestID, entityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

        // Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
        keyArgs, err = entity.ReferenceFieldsValue(reference, row)
        if err != nil {
            return false, nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Composition '%s' - error get fields value", entity.Name, reference.Name))
        }

        // Найти в cache или считать из внешнего сервиса
        exists, rowsComposition, err = s.selectUnsafe(ctx, requestID, txExternalId, options.Entity, options.Fields, options.QueryOptions, useCache, embedError, validate, outTrace, keepRLock, cascadeUp, cascadeDown, toKey, keyArgs...)
        if err != nil {
            return false, nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition '%s', reference Entity '%s' - ERROR get", entity.Name, compositionField.Name, options.Entity.Name)).PrintfError()
        }

        if exists && rowsComposition != nil {

            // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
            xmlName := compositionField.GetXmlNameFromTag(true) // Считаем со ссылочного поля
            if err = options.Entity.SetXmlNameValueSlice(rowsComposition, xmlName); err != nil {
                return false, nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition '%s', reference Entity '%s' - ERROR set XMLName", entity.Name, compositionField.Name, options.Entity.Name)).PrintfError()
            }
        }

        _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

        return exists, rowsComposition, keyArgs, nil
    }
    return false, nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storage != nil && entity != nil && row != nil && compositionField != nil {}", []interface{}{s, entity, row, compositionField}).PrintfError()
}

// processGetComposition проверить наличие - FK 1:M
func (s *Service) processGetComposition(ctx context.Context, requestID uint64, txExternalId uint64, entity *_meta.Entity, row *_meta.Object, queryOptions storage.QueryOptions, useCache bool, embedError bool, validate bool, outTrace bool, keepRLock bool, cascadeUp int, cascadeDown int, mess *_mes.Messages) (err error) {
    if s != nil && s.storage != nil && entity != nil && row != nil {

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
        for _, compositionField := range entity.CompositionMap {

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
            compositionFieldValue, err := entity.FieldValue(compositionField, row)
            if err != nil {
                return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Composition field='%s' value by in index", entity.Name, compositionField.Name))
            }

            // Найдем строку через ссылочное поле compositionField
            exists, rowsComposition, keyArgs, err := s.getComposition(ctx, requestID, txExternalId, entity, row, compositionField, queryOptions, useCache, embedError, validate, outTrace, keepRLock, cascadeUp, cascadeDown)
            if err != nil {
                //return _err.WithCauseTyped(_err.ERR_ERROR, requestID, errInner, fmt.Sprintf("Entity '%s', Composition ='%s' - ERROR get row", entity.Name, reference.Name))
                return err
            }

            if exists && rowsComposition != nil {

                //rowsRefPtrValue := reflect.ValueOf(&rowsComposition.Val) // приведем структуру к тиму указателя на произвольный интерфейс
                rowsRefPtrValue := reflect.ValueOf(rowsComposition.PtrValue) // приведем структуру к тиму указателя на произвольный интерфейс

                // Если типы можно присваивать
                if reflect.TypeOf(rowsRefPtrValue.Interface()).AssignableTo(compositionField.ReflectType()) {
                    _log.Debug("Reference Composition - Entity FOUND: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

                    compositionFieldValue.Set(rowsRefPtrValue)                  // Встроим ссылку на slice в структуру
                    row.SetCompositionUnsafe(compositionField, rowsComposition) // Сохранить объект как reference на поле

                    { // Добавить себя в реверсивную ссылку Composition-Association
                        if toReference := reference.ToReference(); toReference != nil {

                            // Реверсивная reference должна быть типа Association
                            if toReference.Type == _meta.REFERENCE_TYPE_ASSOCIATION {

                                // toReference.Field - поле зеркального данному Composition-Association
                                if associationField := toReference.Field(); associationField != nil {

                                    var rowAssociation *_meta.Object

                                    // Создать копию объекта без тегов, чтобы исключить рекурсии при выводе в JSON / XML
                                    // Сформировать выходную структуру - все поля, но без tag
                                    if rowAssociation, err = s.newRowAllEmptyTag(requestID, entity); err != nil {
                                        return err
                                    } else {
                                        // Скопируем только
                                        _log.Debug("Deep Copy Struct - rowAssociation: entityName", entity.Name)
                                        if err = entity.CopyStructByFieldName(row, rowAssociation, row.Fields); err != nil {
                                            return err
                                        }
                                    }

                                    // По всем строкам Composition проставим ссылку на Association
                                    for _, rowComposition := range rowsComposition.Objects {

                                        // найдем значение поля, в которое поместить структуру
                                        associationFieldValue, err := entity.FieldValue(associationField, rowComposition)
                                        if err != nil {
                                            return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition ='%s' - ToEntity '%s', ToReference '%s' ERROR get Association field='%s' value by in index", entity.Name, reference.Name, toEntity.Name, toReference.Name, associationField.Name))
                                        }

                                        associationFieldValue.Set(reflect.ValueOf(rowAssociation.PtrValue))   // Встроим ссылку на структуру в структуру
                                        rowComposition.SetAssociationUnsafe(associationField, rowAssociation) // Сохранить копию текущей строки как Association на поле

                                    }
                                } else {
                                    return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition ='%s' - ToEntity '%s', ToReference '%s' empty field pointer", entity.Name, reference.Name, toEntity.Name, toReference.Name))
                                }
                            } else {
                                return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Composition ='%s' - ToEntity '%s', ToReference '%s' incorrect reference type '%s'", entity.Name, reference.Name, toEntity.Name, toReference.Name, toReference.Type))
                            }
                        }
                    } // Добавить себя в реверсивную ссылку Composition-Association

                } else {
                    return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' incompatible Struct type CompositionField='%s' CompositionFieldType='%s', rowRefPtrType='%s'", entity.Name, compositionField.Name, compositionField.ReflectType().String(), reflect.TypeOf(rowsRefPtrValue.Interface()).String())).PrintfError()
                }
            } else {
                _log.Debug("Reference Composition - Entity NOT FOUND: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields, keyArgs", requestID, entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString(), keyArgs)

                // Ссылка обязательная - ошибка
                if reference.Required {
                    mes := _mes.NewTypedMessage(requestID, _mes.MES_CRUD_REFERENCE_DOES_NOT_EXISTS_ERROR, entity.Name, compositionField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))
                    mess.AddMessage(&mes)
                    //} else {
                    //	// Если все аргументы были пустыми, то нормальная ситуация для опционального ключа
                    //	if !_meta.ArgsAllEmpty(keyArgs) {
                    //		mes := _mes.NewTypedMessage(requestID, _mes.MES_CRUD_REFERENCE_DOES_NOT_EXISTS_ERROR, entity.Name, compositionField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))
                    //		mess.AddMessage(&mes)
                    //	}
                }

                continue
            }
        }

        _log.Debug("SUCCESS - Reference Composition: requestID, entityName, duration", requestID, entity.Name, time.Now().Sub(tic))

        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storage != nil && entity != nil && row != nil {}", []interface{}{s, entity, row}).PrintfError()
}
