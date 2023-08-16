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

// getAssociation извлечь данные в struct - FK 1:M
func (s *Service) getAssociation(ctx context.Context, requestID uint64, row *_meta.Object, associationField *_meta.Field, queryOptions _meta.QueryOptions, cascadeUp int, cascadeDown int) (exists bool, associationRow *_meta.Object, keyArgs []interface{}, err error) {
    if s != nil && s.storageMap != nil && row != nil && row.Entity != nil && associationField != nil && row.Options != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                associationRow = nil
                keyArgs = nil
                err = _recover.GetRecoverError(r, requestID, "getAssociation", row.Entity.Name)
            }
        }()

        _log.Debug("START: requestID, row.EntityName", requestID, row.Entity.Name)

        var queryOptionsParseRef *QueryOptionsParse
        var processOptionsRef *_meta.Options
        tic := time.Now()
        reference := associationField.Reference()
        toEntity := reference.ToEntity()
        toKey := reference.ToKey()

        _log.Debug("Reference: requestID, row.EntityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

        // Найдем ссылочную сущность и обработаем параметры запроса
        if queryOptionsParseRef, processOptionsRef, err = s.parseQueryOptionsReference(ctx, requestID, toEntity, associationField, queryOptions); err != nil {
            return false, nil, nil, err
        }

        // Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
        keyArgs, err = row.ReferenceFieldsValue(reference)
        if err != nil {
            return false, nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Association '%s' - error get fields value", row.Entity.Name, reference.Name))
        }

        // Найти в cache или считать из внешнего сервиса
        exists, associationRow, err = s.getUnsafe(ctx, requestID, queryOptionsParseRef.Entity, processOptionsRef, queryOptionsParseRef.Fields, queryOptionsParseRef.QueryOptions, cascadeUp, cascadeDown, toKey, keyArgs...)
        if err != nil {
            return false, nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Association '%s', reference Entity '%s' - ERROR get", row.Entity.Name, associationField.Name, queryOptionsParseRef.Entity.Name)).PrintfError()
        }

        if exists && associationRow != nil {
            // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
            xmlName := associationField.GetXmlNameFromTag(true) // Считаем со ссылочного поля
            if err = associationRow.SetXmlNameValue(xmlName); err != nil {
                return false, nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Association '%s', reference Entity '%s' - ERROR set XMLName", row.Entity.Name, associationField.Name, queryOptionsParseRef.Entity.Name)).PrintfError()
            }
        }

        _log.Debug("SUCCESS: requestID, row.EntityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))

        return exists, associationRow, keyArgs, nil
    }
    return false, nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && row != nil && row.Entity != nil && associationField != nil && row.Options != nil {}", []interface{}{s, row, associationField}).PrintfError()
}

// processGetAssociation проверить наличие - FK M:1
func (s *Service) processGetAssociation(ctx context.Context, requestID uint64, row *_meta.Object, queryOptions _meta.QueryOptions, cascadeUp int, cascadeDown int, mess *_mes.Messages) (err error) {
    if s != nil && s.storageMap != nil && row != nil && row.Entity != nil && row.Options != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                err = _recover.GetRecoverError(r, requestID, "processGetAssociation", row.Entity.Name)
            }
        }()

        _log.Debug("START: requestID, row.EntityName", requestID, row.Entity.Name)

        tic := time.Now()

        // На вход получаем только указатели на struct
        if row.RV.Kind() != reflect.Ptr || reflect.Indirect(row.RV).Kind() != reflect.Struct {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "row.Value must to be pointer to struct", []interface{}{row.RV.Kind().String(), reflect.Indirect(row.RV).Kind()}).PrintfError()
        }

        // По всем виртуальным поля
        associationMap := row.Entity.AssociationMap()
        for _, associationField := range associationMap {

            reference := associationField.Reference()
            if reference == nil {
                return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s', Association '%s' - empty 'Reference' pointer", row.Entity.Name, reference.Name)).PrintfError()
            }

            toEntity := reference.ToEntity()
            if toEntity == nil {
                return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s', Association '%s' - empty 'toEntity' pointer", row.Entity.Name, reference.Name)).PrintfError()
            }

            toKey := reference.ToKey()
            if toKey == nil {
                return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s', Association '%s' - empty 'toKey' pointer", row.Entity.Name, reference.Name)).PrintfError()
            }

            // проверим, что поле в есть в списке ограничений
            if row.Fields != nil && len(row.Fields) > 0 {
                if _, ok := row.Fields[associationField.Name]; !ok {
                    _log.Debug("Reference Association - Skip out by outFields restriction: requestID, row.EntityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
                    continue
                } else {
                    _log.Debug("Reference Association - PROCESS: requestID, row.EntityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
                }
            }

            //if opt, err := s.parseQueryOptions2(requestID, toEntity, nil, queryOptions); err != nil {
            //    return err
            //} else {
            //    _ = opt
            //}

            // найдем значение поля, в которое поместить структуру
            associationFieldRV, err := row.FieldRV(associationField)
            if err != nil {
                return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Association field='%s' value by in index", row.Entity.Name, associationField.Name))
            }

            // Найдем строку через ссылочное поле associationField
            exists, associationRow, keyArgs, err := s.getAssociation(ctx, requestID, row, associationField, queryOptions, cascadeUp, cascadeDown)
            if err != nil {
                return err
            }

            if exists && associationRow != nil {
                // Если типы можно присваивать
                if reflect.TypeOf(associationRow.Value).AssignableTo(associationField.ReflectType()) {
                    _log.Debug("Reference Association - Entity FOUND: requestID, row.EntityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

                    associationFieldRV.Set(associationRow.RV)
                    // Сохранить объект как reference на поле
                    if err = row.SetAssociationUnsafe(associationField, associationRow); err != nil {
                        return err
                    }

                    //if associationRow != nil {
                    //	exprFieldRV := associationFieldRV
                    //	_log.Info(fmt.Sprintf("associationField.Name='%s', 1 - exprFieldRV.String()='%s'", associationField.Name, exprFieldRV.String()))
                    //
                    //	// Извлечем из interface{} *struct{}
                    //	exprFieldRV = reflect.Indirect(exprFieldRV) // *interface{} -> interface{}
                    //	_log.Info(fmt.Sprintf("associationField.Name='%s', 2 - exprFieldRV.String()='%s'", associationField.Name, exprFieldRV.String()))
                    //
                    //	if exprFieldRV.IsValid() {
                    //		exprFieldRV = reflect.ValueOf(exprFieldRV.Interface()) // *struct{}
                    //		_log.Info(fmt.Sprintf("associationField.Name='%s', 3 - exprFieldRV.String()='%s'", associationField.Name, exprFieldRV.String()))
                    //
                    //		exprFieldRV = reflect.Indirect(exprFieldRV) // struct
                    //		_log.Info(fmt.Sprintf("associationField.Name='%s', 4 - exprFieldRV.String()='%s'/n", associationField.Name, exprFieldRV.String()))
                    //
                    //		if exprFieldRV.IsValid() {
                    //			exprFieldRV = reflect.ValueOf(exprFieldRV.Interface()) // *struct{}
                    //			_log.Info(fmt.Sprintf("associationField.Name='%s', 5 - exprFieldRV.String()='%s'", associationField.Name, exprFieldRV.String()))
                    //
                    //			exprFieldRV = reflect.Indirect(exprFieldRV) // struct
                    //			_log.Info(fmt.Sprintf("associationField.Name='%s', 6 - exprFieldRV.String()='%s'/n", associationField.Name, exprFieldRV.String()))
                    //		}
                    //	}
                    //}
                } else {
                    return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' incompatible Struct type AssociationField='%s' AssociationFieldType='%s', rowRefPtrType='%s'", row.Entity.Name, associationField.Name, associationField.ReflectType().String(), reflect.TypeOf(associationRow.Value).String())).PrintfError()
                }
            } else {
                _log.Debug("Reference Association - Entity NOT FOUND: requestID, row.EntityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields, keyArgs", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString(), keyArgs)

                // Ссылка обязательная - ошибка
                if reference.Required {
                    mes := _mes.NewTypedMessage(requestID, _mes.MES_API_REFERENCE_DOES_NOT_EXISTS_ERROR, row.Entity.Name, associationField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))
                    mess.AddMessage(&mes)
                } else {
                    // Если все аргументы были пустыми, то нормальная ситуация для опционального ключа
                    if !_meta.ArgsAllEmpty(keyArgs) {
                        mes := _mes.NewTypedMessage(requestID, _mes.MES_API_REFERENCE_DOES_NOT_EXISTS_ERROR, row.Entity.Name, associationField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))
                        mess.AddMessage(&mes)
                    }
                }

                continue
            }
        }

        _log.Debug("SUCCESS - Reference Association: requestID, row.EntityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))

        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && row != nil && row.Entity != nil && row.Options != nil {}", []interface{}{s, row}).PrintfError()
}
