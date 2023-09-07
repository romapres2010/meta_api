package apiservice

import (
    "context"
    "fmt"
    "time"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
    _recover "github.com/romapres2010/meta_api/pkg/common/recover"
)

// getAssociation извлечь данные в struct - FK 1:M
func (s *Service) getAssociation(ctx context.Context, requestID uint64, rowIn *_meta.Object, rowOut *_meta.Object, associationField *_meta.Field, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool) (associationRow *_meta.Object, keyArgs []interface{}, err error) {
    if s != nil && s.storageMap != nil && rowOut != nil && rowOut.Entity != nil && associationField != nil && rowOut.Options != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                associationRow = nil
                keyArgs = nil
                err = _recover.GetRecoverError(r, requestID, "getAssociation", rowOut.Entity.Name)
            }
        }()

        _log.Debug("START: requestID, rowOut.EntityName", requestID, rowOut.Entity.Name)

        var optionsRef *_meta.Options
        tic := time.Now()
        reference := associationField.Reference()
        toEntity := reference.ToEntity()
        toKey := reference.ToKey()
        exists := false

        _log.Debug("Reference: requestID, rowOut.EntityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, rowOut.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

        // Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
        keyArgs, err = rowOut.ReferenceFieldsValue(reference)
        if err != nil {
            return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Association '%s' - error get fields value", rowOut.Entity.Name, reference.Name))
        }

        // По пустому ключу не ищем
        if _meta.ArgsAllEmpty(keyArgs) {
            return nil, nil, nil
        }

        if optionsRef, err = s.parseQueryOptions(ctx, requestID, rowOut.Options.Key+".association."+toEntity.Name, toEntity, associationField, rowOut.Options.QueryOptionsDown, rowOut.Options.Global); err != nil {
            return nil, nil, err
        }

        // Найти в cache или считать из внешнего сервиса
        exists, associationRow, err = s.getUnsafe(ctx, requestID, optionsRef.Entity, optionsRef, cascadeUp, cascadeDown, toKey, keyArgs...)
        if err != nil {
            return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Association '%s', reference Entity '%s' - ERROR get", rowOut.Entity.Name, associationField.Name, optionsRef.Entity.Name)).PrintfError()
        }

        if exists && associationRow != nil && associationRow.Options.Global.OutFormat == "xml" {
            // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
            xmlName := associationField.GetXmlNameFromTag(true) // Считаем со ссылочного поля
            if err = associationRow.SetXmlNameValue(xmlName); err != nil {
                return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Association '%s', reference Entity '%s' - ERROR set XMLName", rowOut.Entity.Name, associationField.Name, optionsRef.Entity.Name)).PrintfError()
            }
        }

        _log.Debug("SUCCESS: requestID, rowOut.EntityName, duration", requestID, rowOut.Entity.Name, time.Now().Sub(tic))

        return associationRow, keyArgs, nil
    }
    return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && rowOut != nil && rowOut.Entity != nil && associationField != nil && rowOut.Options != nil {}", []interface{}{s, rowOut, associationField}).PrintfError()
}

//// processGetAssociation проверить наличие - FK M:1
//func (s *Service) processGetAssociation(ctx context.Context, requestID uint64, row *_meta.Object, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool, mess *_mes.Messages) (err error) {
//    if s != nil && s.storageMap != nil && row != nil && row.Entity != nil && row.Options != nil {
//
//        // Функция восстановления после паники в reflect
//        defer func() {
//            r := recover()
//            if r != nil {
//                err = _recover.GetRecoverError(r, requestID, "processGetAssociation", row.Entity.Name)
//            }
//        }()
//
//        _log.Debug("START: requestID, row.EntityName", requestID, row.Entity.Name)
//
//        tic := time.Now()
//        errors := _err.Errors{}
//
//        // На вход получаем только указатели на struct
//        if row.RV.Kind() != reflect.Ptr || reflect.Indirect(row.RV).Kind() != reflect.Struct {
//            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "row.Value must be pointer to struct", []interface{}{row.RV.Kind().String(), reflect.Indirect(row.RV).Kind()}).PrintfError()
//        }
//
//        // По всем виртуальным поля
//        associationMap := row.Entity.AssociationMap()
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
//                    _log.Debug("Reference Association - Skip out by outFields restriction: requestID, row.EntityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
//                    continue
//                } else {
//                    _log.Debug("Reference Association - PROCESS: requestID, row.EntityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
//                }
//            }
//
//            // найдем значение поля, в которое поместить структуру
//            associationFieldRV, err := row.FieldRV(associationField)
//            if err != nil {
//                errors.Append(requestID, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Association field='%s' value by in index", row.Entity.Name, associationField.Name)))
//                continue
//            }
//
//            if !(associationFieldRV.IsValid()) {
//                continue
//            }
//
//            // Найдем строку через ссылочное поле associationField
//            associationRow, keyArgs, err := s.getAssociation(ctx, requestID, row, associationField, action, cascadeUp, cascadeDown, validate, calculate)
//            if err != nil {
//                errors.Append(requestID, err)
//            } else {
//                if associationRow != nil {
//
//                    //_log.Info(fmt.Sprintf("associationField.Name='%s', 1 - exprFieldRV.String()='%s'", associationField.Name, reflect.TypeOf(associationRow.Value).String()))
//                    //_log.Info(fmt.Sprintf("associationField.Name='%s', 2 - exprFieldRV.String()='%s'", associationField.Name, associationField.ReflectType().String()))
//                    //_log.Info(fmt.Sprintf("associationField.Name='%s', 3 - exprFieldRV.String()='%s'", associationField.Name, associationFieldRV.String()))
//
//                    // Если типы можно присваивать
//                    //if reflect.TypeOf(associationRow.Value).AssignableTo(reflect.TypeOf(associationFieldRV.Interface())) {
//                    if reflect.TypeOf(associationRow.Value).AssignableTo(associationField.ReflectType()) {
//                        _log.Debug("Reference Association - Entity FOUND: requestID, row.EntityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
//
//                        associationFieldRV.Set(associationRow.RV)
//
//                        // Сохранить объект как reference на поле
//                        if err = row.SetAssociationUnsafe(associationField, associationRow); err != nil {
//                            errors.Append(requestID, err)
//                            continue
//                        }
//
//                        //if associationRow != nil {
//                        //	exprFieldRV := associationFieldRV
//                        //	_log.Info(fmt.Sprintf("associationField.Name='%s', 1 - exprFieldRV.String()='%s'", associationField.Name, exprFieldRV.String()))
//                        //
//                        //	// Извлечем из interface{} *struct{}
//                        //	exprFieldRV = reflect.Indirect(exprFieldRV) // *interface{} -> interface{}
//                        //	_log.Info(fmt.Sprintf("associationField.Name='%s', 2 - exprFieldRV.String()='%s'", associationField.Name, exprFieldRV.String()))
//                        //
//                        //	if exprFieldRV.IsValid() {
//                        //		exprFieldRV = reflect.ValueOf(exprFieldRV.Interface()) // *struct{}
//                        //		_log.Info(fmt.Sprintf("associationField.Name='%s', 3 - exprFieldRV.String()='%s'", associationField.Name, exprFieldRV.String()))
//                        //
//                        //		exprFieldRV = reflect.Indirect(exprFieldRV) // struct
//                        //		_log.Info(fmt.Sprintf("associationField.Name='%s', 4 - exprFieldRV.String()='%s'/n", associationField.Name, exprFieldRV.String()))
//                        //
//                        //		if exprFieldRV.IsValid() {
//                        //			exprFieldRV = reflect.ValueOf(exprFieldRV.Interface()) // *struct{}
//                        //			_log.Info(fmt.Sprintf("associationField.Name='%s', 5 - exprFieldRV.String()='%s'", associationField.Name, exprFieldRV.String()))
//                        //
//                        //			exprFieldRV = reflect.Indirect(exprFieldRV) // struct
//                        //			_log.Info(fmt.Sprintf("associationField.Name='%s', 6 - exprFieldRV.String()='%s'/n", associationField.Name, exprFieldRV.String()))
//                        //		}
//                        //	}
//                        //}
//                    } else {
//                        //return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' incompatible Struct type AssociationField='%s' AssociationFieldType='%s', rowRefPtrType='%s'", row.Entity.Name, associationField.Name, associationField.ReflectType().String(), reflect.TypeOf(associationRow.Value).String())).PrintfError()
//                        //return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' incompatible Struct type AssociationField='%s' AssociationFieldType='%s', rowRefPtrType='%s'", row.Entity.Name, associationField.Name, reflect.TypeOf(associationFieldRV.Interface()).String(), reflect.TypeOf(associationRow.Value).String())).PrintfError()
//                        errors.Append(requestID, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' incompatible Struct type AssociationField='%s' AssociationFieldType='%s', rowRefPtrType='%s'", row.Entity.Name, associationField.Name, associationFieldRV.String(), associationRow.RV.String())).PrintfError())
//                    }
//                } else {
//                    _log.Debug("Reference Association - Entity NOT FOUND: requestID, row.EntityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields, keyArgs", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString(), keyArgs)
//
//                    // Ссылка обязательная - ошибка
//                    if reference.Required {
//                        mes := _mes.NewTypedMessage(requestID, _mes.MES_API_REFERENCE_DOES_NOT_EXISTS_ERROR, row.Entity.Name, associationField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))
//                        mess.AddMessage(&mes)
//                    } else {
//                        // Если все аргументы были пустыми, то нормальная ситуация для опционального ключа
//                        if !_meta.ArgsAllEmpty(keyArgs) {
//                            mes := _mes.NewTypedMessage(requestID, _mes.MES_API_REFERENCE_DOES_NOT_EXISTS_ERROR, row.Entity.Name, associationField.Name, reference.FieldsString(), toEntity.Name, toKey.Name, toKey.FieldsString(), _meta.ArgsToString("','", keyArgs...))
//                            mess.AddMessage(&mes)
//                        }
//                    }
//                }
//            }
//        }
//
//        _log.Debug("SUCCESS - Reference Association: requestID, row.EntityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
//
//        return nil
//    }
//    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && row != nil && row.Entity != nil && row.Options != nil {}", []interface{}{s, row}).PrintfError()
//}
