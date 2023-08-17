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

func (s *Service) prePutAssociation(ctx context.Context, requestID uint64, row *_meta.Object, associationField *_meta.Field, action _meta.ExprAction, cascadeUp int, cascadeDown int) (associationRow *_meta.Object, keyArgs []interface{}, err error) {
    if s != nil && row != nil && row.Entity != nil && associationField != nil && row.Options != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                associationRow = nil
                keyArgs = nil
                err = _recover.GetRecoverError(r, requestID, "prePutAssociation", row.Entity.Name)
            }
        }()

        _log.Debug("START: requestID, entityName", requestID, row.Entity.Name)

        var optionsRef *_meta.Options
        tic := time.Now()
        reference := associationField.Reference()
        toEntity := reference.ToEntity()
        toKey := reference.ToKey()

        _log.Debug("Reference: requestID, entityName, reference.Name, toEntity.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

        // найдем значение поля, в котором хранятся входные данные, они имеют формат произвольного интерфейса
        associationFieldRV, err := row.FieldRV(associationField)
        if err != nil {
            return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Association field='%s' value by in index", row.Entity.Name, associationField.Name))
        }

        // Проверим, что есть данные для копирования
        if associationFieldRV.IsValid() && !associationFieldRV.IsNil() && !associationFieldRV.IsZero() {

            if optionsRef, err = s.parseQueryOptions(requestID, toEntity, associationField, row.Options.QueryOptionsDown); err != nil {
                return nil, nil, err
            }

            // Сформируем список критериев для поиска по ключу - порядок полей должен совпадать
            keyArgs, err = row.ReferenceFieldsValue(reference)
            if err != nil {
                return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s', Association '%s' - error get fields value", row.Entity.Name, reference.Name))
            }

            // Создадим структуру под список полей
            associationRow, err = s.newRowRestrict(requestID, toEntity, optionsRef)
            if err != nil {
                return nil, nil, err
            }

            //_log.Info(fmt.Sprintf("associationField.Name='%s', 3 - exprFieldRV.String()='%s'", associationField.Name, associationFieldRV.String()))

            // Два режима работы, либо получаем на вход *struct{}, либо *map[string]interface{}
            if associationFieldRV.Kind() == reflect.Ptr && reflect.Indirect(associationFieldRV).Kind() == reflect.Struct {

                // Если получили *struct{}, то можем брать ее напрямую - конвертация не нужна
                // TODO - вложенные *struct{} нужно разобрать в Object и выстроить association и composition
                associationRow.SetFromRV(associationFieldRV)

            } else {

                // Ожидаем получить на вход *map[string]interface{} - скопируем только те поля, которые нужные в ответе
                if err = toEntity.CopyMapToStruct(reflect.Indirect(reflect.Indirect(associationFieldRV)).Interface(), associationRow, optionsRef.Fields); err != nil {
                    // Если ошибки встраиваем
                    if row.Options.EmbedError && associationRow != nil {
                        localErrors := _err.Errors{}
                        localErrors.Append(requestID, err)

                        // Встроить ошибки
                        if err = associationRow.SetErrorValue(&localErrors); err != nil {
                            return nil, nil, err
                        }

                    } else {
                        // Ошибки не встраиваем
                        //errors.Append(requestID, err) // накапливаем ошибки
                        errLocal := _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("CopyMapToStruct error - Entity '%s', PK['%s'], Association '%s'", row.Entity.Name, _meta.ArgsToString("','", associationRow.PKValue()...), associationField.Name))
                        return nil, nil, errLocal
                    }
                } else {
                    if associationRow != nil {
                        // Для корректного разбора XML нужно задать значение для поля XMLName https://pkg.go.dev/encoding/xml#Marshal
                        xmlName := associationField.GetXmlNameFromTag(true) // Считаем со ссылочного поля
                        if err = associationRow.SetXmlNameValue(xmlName); err != nil {
                            return nil, nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s', Association '%s', reference Entity '%s' - ERROR set XMLName", row.Entity.Name, associationField.Name, optionsRef.Entity.Name)).PrintfError()
                        }
                    }
                }
            }

            { // Рекурсивная обработка каскадно
                mess := _mes.Messages{}
                localErrors := _err.Errors{}
                // TODO - обработать ошибки от рекурсии
                if err = s.processPrePut(ctx, requestID, nil, associationRow, action, cascadeUp, cascadeDown, &mess, &localErrors); err != nil {
                    return nil, nil, err
                }
            } // Рекурсивная обработка каскадно

            _log.Debug("SUCCESS: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))

            return associationRow, keyArgs, nil

        } else {
            // Данных нет, обрабатывать не чего
            return nil, nil, nil
        }
    }
    return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && row != nil && row.Entity != nil  && associationField != nil && row.Options != nil {}", []interface{}{s, row, associationField}).PrintfError()
}

func (s *Service) processPrePutAssociation(ctx context.Context, requestID uint64, row *_meta.Object, action _meta.ExprAction, cascadeUp int, cascadeDown int, mess *_mes.Messages) (err error) {
    if s != nil && row != nil && row.Entity != nil && row.Options != nil {

        // Функция восстановления после паники в reflect
        defer func() {
            r := recover()
            if r != nil {
                err = _recover.GetRecoverError(r, requestID, "processPrePutAssociation", row.Entity.Name)
            }
        }()

        _log.Debug("START: requestID, entityName", requestID, row.Entity.Name)

        tic := time.Now()

        // На вход получаем только указатели на struct
        if row.RV.Kind() != reflect.Ptr || reflect.Indirect(row.RV).Kind() != reflect.Struct {
            //return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "row.Value must to be pointer to struct", []interface{}{row.RV.Kind().String(), reflect.Indirect(row.RV).Kind()}).PrintfError()
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "row.Value must to be pointer to struct", []interface{}{row.RV.String(), reflect.Indirect(row.RV).Kind()}).PrintfError()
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
                    _log.Debug("Reference Association - Skip out by outFields restriction: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
                    continue
                } else {
                    _log.Debug("Reference Association - PROCESS: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())
                }
            }

            // Найдем значение поля, которое содержит не разобранные данные, в него же поместим структуру
            associationFieldRV, err := row.FieldRV(associationField)
            if err != nil {
                return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Entity '%s' - ERROR get Association field='%s' value by in index", row.Entity.Name, associationField.Name))
            }

            // Если исходных данных нет, то пробросим
            if !(associationFieldRV.IsValid() && !associationFieldRV.IsZero()) {
                continue
            }

            // Сформируем строку через ссылочное поле associationField
            associationRow, keyArgs, err := s.prePutAssociation(ctx, requestID, row, associationField, action, cascadeUp, cascadeDown)
            if err != nil {
                return err
            }

            if associationRow != nil {
                // Если типы можно присваивать
                if reflect.TypeOf(associationRow.Value).AssignableTo(associationField.ReflectType()) {
                    _log.Debug("Reference Association - Entity FOUND: requestID, row.EntityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString())

                    associationFieldRV.Set(associationRow.RV)
                    // Сохранить объект как reference на поле
                    if err = row.SetAssociationUnsafe(associationField, associationRow); err != nil {
                        return err
                    }
                } else {
                    // TODO - переделать все аналогичные ошибки на .String()
                    return _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' incompatible Struct type AssociationField='%s' AssociationFieldType='%s', rowRefPtrType='%s'", row.Entity.Name, associationField.Name, associationFieldRV.String(), associationRow.RV.String())).PrintfError()
                }
            } else {
                _log.Debug("Reference Association - Entity NOT FOUND: requestID, entityName, reference.Name, toEntity.Name, toKey.Name, toKey.fields, keyArgs", requestID, row.Entity.Name, reference.Name, toEntity.Name, toKey.Name, toKey.FieldsString(), keyArgs)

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

        _log.Debug("SUCCESS - Reference Association: requestID, entityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))

        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && row != nil && row.Entity != nil && row.Options != nil {}", []interface{}{s, row}).PrintfError()
}
