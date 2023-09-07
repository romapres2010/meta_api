package apiservice

import (
    "context"
    "fmt"
    "time"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _mes "github.com/romapres2010/meta_api/pkg/common/message"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
)

// processMarshal - в ходе разбора сообщения marshaling
func (s *Service) processMarshal(ctx context.Context, requestID uint64, row *_meta.Object, action _meta.ExprAction, cascadeUp int, cascadeDown int, validate bool, calculate bool, checkExists bool, checkNotExists bool, useExistRow bool) (err error) {
    if s != nil && row != nil && row.Entity != nil && row.Options != nil {

        tic := time.Now()
        mess := &_mes.Messages{}
        errors := _err.Errors{}

        _log.Debug("START: requestID, row.EntityName", requestID, row.Entity.Name)

        // Обрабатываем только структуры
        if row.IsSlice {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if row.IsSlice {}", []interface{}{s, row}).PrintfError()
        } else {

            { // Если строка существует по PK UK - взять ее, иначе ошибка
                if useExistRow {
                    for _, key := range row.Entity.Keys {
                        if key != nil && (key.Type == _meta.KEY_TYPE_PK || key.Type == _meta.KEY_TYPE_UK) {
                            exists, rowUK, keyArgs, err := s.getByKeyUnsafe(ctx, requestID, row.Entity, row.Options, row, key)
                            if err != nil {
                                errors.Append(requestID, err)
                            } else {
                                if exists {
                                    row.SetFromRV(rowUK.RV) // возьмем найденную строку
                                    break                   // Не проверяем, что по разным PK UK, получены разные строки
                                } else {
                                    // Данных не найдено при заполненном ключе
                                    if !_meta.ArgsAllEmpty(keyArgs) {
                                        mes := _mes.NewTypedMessage(requestID, _mes.MES_API_NO_DATA_FOUND_ERROR, row.Entity.Name, key.Name, key.FieldsString(), _meta.ArgsToString("','", keyArgs...))
                                        mess.AddMessage(&mes)
                                    }
                                }
                            }
                        }
                    }
                }
            } // Если строка существует по PK UK - взять ее, иначе ошибка

            // Вычисляемые поля
            if calculate {
                if !row.Options.Global.SkipCalculation {
                    if err = s.processFieldsExpressions(requestID, nil, row, action, mess); err != nil {
                        errors.Append(requestID, err)
                    }
                }
            }

            // Обработать FK M:1 - при отрицательном cascadeUp - обрабатываем все уровни без ограничений
            if len(row.Entity.AssociationMap()) > 0 {
                if cascadeUp != 0 {
                    //  уровень уменьшаем на 1, 0 - означает только себя
                    if err = s.processAssociations(ctx, requestID, row, action, cascadeUp-1, cascadeDown, validate, calculate, s.marshalAssociation); err != nil {
                        errors.Append(requestID, err)
                    }
                } else {
                    // Если разбираем не на всю глубину, то нужно очистить лишние уровни
                    if err = s.clearAssociations(ctx, requestID, row); err != nil {
                        errors.Append(requestID, err)
                    }
                }

            }

            // Обработать FK 1:M - при отрицательном cascadeDown - обрабатываем все уровни без ограничений
            if len(row.Entity.CompositionMap()) > 0 {
                if cascadeDown != 0 {
                    //  уровень уменьшаем на 1, 0 - означает только себя
                    if err = s.processCompositions(ctx, requestID, row, action, cascadeUp, cascadeDown-1, validate, calculate, s.marshalComposition); err != nil {
                        errors.Append(requestID, err)
                    }
                } else {
                    // Если разбираем не на всю глубину, то нужно очистить лишние уровни
                    if err = s.clearCompositions(ctx, requestID, row); err != nil {
                        errors.Append(requestID, err)
                    }
                }
            }

            // Валидация данных
            if validate {
                if row.Options.Global.Validate && s.validator != nil {
                    if err = s.validator.ValidateObject(requestID, row, mess); err != nil {
                        errors.Append(requestID, err)
                    }
                }
            }

            { // Проверка ключей PK, UK - дубль по ключу
                if checkExists || checkNotExists {
                    for _, key := range row.Entity.Keys {
                        if key != nil && (key.Type == _meta.KEY_TYPE_PK || key.Type == _meta.KEY_TYPE_UK) {
                            exists, _, _, err := s.getByKeyUnsafe(ctx, requestID, row.Entity, row.Options, row, key)
                            if err != nil {
                                errors.Append(requestID, err)
                            } else {
                                if exists {
                                    // Найден дубль по ключу
                                    if checkExists {
                                        mes := _mes.NewTypedMessage(requestID, _mes.MES_API_DUPLICATE_VALUE_ON_KEY_ERROR, row.Entity.Name, row.KeyValueString(key))
                                        mess.AddMessage(&mes)
                                    }
                                } else {
                                    // Не найден по ключу
                                    if checkNotExists {
                                        mes := _mes.NewTypedMessage(requestID, _mes.MES_API_NO_DATA_FOUND_ON_KEY_ERROR, row.Entity.Name, row.KeyValueString(key))
                                        mess.AddMessage(&mes)
                                    }
                                }
                            }
                        }
                    }
                }
            } // Проверка ключей PK, UK - дубль по ключу

            if len(errors) > 0 || mess.HasAnyError() {
                _log.Debug("ERROR: requestID, row.EntityName, duration, errors", requestID, row.Entity.Name, time.Now().Sub(tic), errors)

                if mess.HasAnyError() {
                    mesErrors := mess.GetMessages().Errors(row.Options.Global.OutTrace, 3) // Соберем сообщения в набор ошибок
                    errors.AppendErrors(requestID, mesErrors)
                }

                if row.Options.Global.EmbedError { // Встраиваем ошибки в тело данных
                    if err = row.SetErrorValue(&errors); err != nil {
                        errors.Append(requestID, err)
                    }
                } else {
                    return errors.Error(requestID, fmt.Sprintf("Entity '%s', Keys [%s] - marshal error", row.Entity.Name, row.KeysValueString()))
                }
            } else {
                _log.Debug("SUCCESS: requestID, row.EntityName, duration", requestID, row.Entity.Name, time.Now().Sub(tic))
            }

            return nil
        }
    }

    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && row != nil && row.Entity != nil && row.Options != nil {}", []interface{}{s, row}).PrintfError()
}
