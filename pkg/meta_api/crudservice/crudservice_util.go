package crudservice

import (
    "context"
    "fmt"
    "strconv"
    "strings"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
    storage "github.com/romapres2010/meta_api/pkg/meta_api/storageservice"
)

type Options struct {
    Entity           *_meta.Entity        // Обрабатываемая сущность
    Fields           _meta.FieldsMap      // Ограничение на обрабатываемые поля
    QueryOptions     storage.QueryOptions // опции переданные через запрос
    UseCache         bool                 // принудительно считать из внешнего источника
    EmbedError       bool                 // встраивать отдельные типы некритичных ошибок в текст ответа
    Validate         bool                 // проверка данных
    IgnoreExtraField bool                 // игнорировать лишние поля в json
    CascadeUp        int                  // сколько уровней вверх
    CascadeDown      int                  // сколько уровней вниз
    TxExternalId     uint64               // идентификатор внешней транзакции
    NameFormat       string               // формат именования полей в URL запроса
    OutFormat        string               // формат вывода результата 'json', 'yaml', 'xml', 'xsl'
    OutTrace         bool                 // вывод трассировки
    MultiRow         bool                 // признак многострочной обработки
}

func (s *Service) parseQueryOptions(ctx context.Context, requestID uint64, entityName string, inFormat string, queryOptions storage.QueryOptions) (options *Options, err error) {
    if s != nil && s.storage != nil && entityName != "" && queryOptions != nil {

        var (
            skipCacheOption   = queryOptions[s.cfg.QueryOption.SkipCache]        // принудительно считать из внешнего источника
            useCacheOption    = queryOptions[s.cfg.QueryOption.UseCache]         // принудительно использовать кеширование - имеет приоритет над skip_cache
            embedErrorOption  = queryOptions[s.cfg.QueryOption.EmbedError]       // встраивать отдельные типы некритичных ошибок в текст ответа
            validateOption    = queryOptions[s.cfg.QueryOption.Validate]         // выполнять валидация данных
            cascadeUpOption   = queryOptions[s.cfg.QueryOption.CascadeUp]        // сколько уровней вверх по FK
            cascadeDownOption = queryOptions[s.cfg.QueryOption.CascadeDown]      // сколько уровней вниз по FK
            txExternalOption  = queryOptions[s.cfg.QueryOption.TxExternal]       // идентификатор внешней транзакции
            ignoreExtraField  = queryOptions[s.cfg.QueryOption.IgnoreExtraField] // игнорировать лишние поля в параметрах запроса
            nameFormatOption  = queryOptions[s.cfg.QueryOption.NameFormat]       // формат именования полей в параметрах запроса 'json', 'yaml', 'xml', 'xsl', 'name'
            outFormatOption   = queryOptions[s.cfg.QueryOption.OutFormat]        // формат вывода результата 'json', 'yaml', 'xml', 'xsl'
            outTraceOption    = queryOptions[s.cfg.QueryOption.OutTrace]         // вывод трассировки
            multiRowOption    = queryOptions[s.cfg.QueryOption.MultiRow]         // признак многострочной обработки
        )

        options = &Options{}
        options.QueryOptions = queryOptions

        _log.Debug("START: requestID, entityName", requestID, entityName)

        if options.Entity = s.getEntityUnsafe(entityName); options.Entity == nil {
            return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity with name '%s' does not exists", entityName)).PrintfError()
        }

        { // формат в котором заданы поля
            // Если не задано, то формат берем из запроса, иначе "name"
            if nameFormatOption == "" {
                nameFormatOption = "name" // по умолчанию в именах полей
            }

            switch nameFormatOption {
            case "json", "xml", "yaml", "xls", "name":
                options.NameFormat = nameFormatOption
            default:
                return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, fmt.Sprintf("Allowed only '%s'='json', 'yaml', 'xml', 'xsl', 'name'", s.cfg.QueryOption.NameFormat)).PrintfError()
            }
        } // формат в котором заданы поля

        { // формат вывода результата
            // Если не задано, то формат берем из запроса, иначе формат запроса
            if outFormatOption == "" {
                outFormatOption = inFormat // по умолчанию формат запроса
            }

            switch outFormatOption {
            case "json", "xml", "yaml", "xls":
                options.OutFormat = outFormatOption
            default:
                return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, fmt.Sprintf("Allowed only '%s'='json', 'yaml', 'xml', 'xsl'", s.cfg.QueryOption.OutFormat)).PrintfError()
            }
        } // формат вывода результата

        // Кеширование может быть запрещено на уровне отдельного запроса или для сущности в целом, принудительно включение кеширование для отдельного запроса имеет приоритет
        options.UseCache = !(skipCacheOption == "true" || options.Entity.SkipCache) || useCacheOption == "true"

        options.IgnoreExtraField = ignoreExtraField == "true"

        options.EmbedError = embedErrorOption == "true"

        options.MultiRow = multiRowOption == "true"

        options.OutTrace = outTraceOption == "true"

        options.Validate = validateOption == "true" // валидация по умолчанию выключена

        // сколько уровней вверх по FK
        if cascadeUpOption != "" {
            if options.CascadeUp, err = strconv.Atoi(cascadeUpOption); err != nil {
                return nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("'%s' options is incorrect integer '%s'", s.cfg.QueryOption.CascadeUp, cascadeUpOption))
            }
        }

        // сколько уровней вниз по FK
        if cascadeDownOption != "" {
            if options.CascadeDown, err = strconv.Atoi(cascadeDownOption); err != nil {
                return nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("'%s' options is incorrect integer '%s'", s.cfg.QueryOption.CascadeDown, cascadeDownOption))
            }
        }

        // идентификатор внешней транзакции
        if txExternalOption != "" {
            if options.TxExternalId, err = strconv.ParseUint(txExternalOption, 10, 64); err != nil {
                return nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("'%s' options is incorrect uinteger '%s'", s.cfg.QueryOption.TxExternal, txExternalOption))
            }
        }

        { // Сформируем ограничение на поля
            var outFields []string
            // фильтрация список полей в ответе
            fieldsOption, ok := queryOptions[s.cfg.QueryOption.Fields]
            if ok {
                // Если в запросе есть квалификатор [fields], но в нем пусто, то выводим только PK поля
                if fieldsOption != "" {
                    outFields = strings.Split(fieldsOption, ",")
                } else {
                    // Если пусто, то будут выбраны поля PK
                    outFields = options.Entity.PKFieldsName() // Только поля первичного ключа
                }
            } else {
                // Если нет квалификатора [fields], то все поля без ограничений
                outFields = nil
            }

            // Если нет квалификатора [fields], то все поля без ограничений
            if options.Fields, err = s.constructFieldsMap(requestID, options.Entity, outFields, options.NameFormat, options.IgnoreExtraField, false); err != nil {
                return nil, err
            }

        } // Сформируем ограничение на поля

        return options, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storage != nil && entityName != '' && queryOptions != nil {}", []interface{}{s, entityName, queryOptions}).PrintfError()
}

// parseQueryOptionsReference - сформировать опции запроса для каскадного вызова
func (s *Service) parseQueryOptionsReference(ctx context.Context, requestID uint64, entity *_meta.Entity, referenceField *_meta.Field, queryOptionsIn map[string]string) (options *Options, err error) {
    if s != nil && s.storage != nil && entity != nil && queryOptionsIn != nil && referenceField != nil && referenceField.Reference() != nil {

        var (
            fieldsOption     = queryOptionsIn[s.cfg.QueryOption.Fields] // список полей
            orderOption      = queryOptionsIn[s.cfg.QueryOption.DbOrder]
            ignoreExtraField = queryOptionsIn[s.cfg.QueryOption.IgnoreExtraField] // идентификатор внешней транзакции
            nameFormatOption = queryOptionsIn[s.cfg.QueryOption.NameFormat]
            outFields        []string
            queryOptionsOut  = make(map[string]string)
        )

        options = &Options{}
        options.Entity = entity
        options.QueryOptions = queryOptionsOut
        options.IgnoreExtraField = ignoreExtraField != "true"

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        if referenceField.Reference().ToEntity() != entity {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if referenceField.Reference().toEntity != entity {}", []interface{}{referenceField.Reference().ToEntity(), entity})
        }

        // Если не задано, то формат берем из запроса, иначе "name"
        if nameFormatOption == "" {
            // по умолчанию в именах полей
            nameFormatOption = "name"
        }
        options.NameFormat = nameFormatOption

        { // [db_order] для вложенной сущности
            if orderOption != "" {
                orderFields := strings.Split(orderOption, ",")
                var orderRefFields []string
                for _, orderField := range orderFields {
                    // Если наша сущность присутствует, то скопируем сортировку для под запроса
                    if strings.HasPrefix(orderField, referenceField.GetTagName(options.NameFormat, true)+".") {
                        fieldName := strings.TrimPrefix(orderField, referenceField.GetTagName(options.NameFormat, true)+".")
                        orderRefFields = append(orderRefFields, fieldName)
                    }
                }
                if len(orderRefFields) > 0 {
                    queryOptionsOut[s.cfg.QueryOption.DbOrder] = strings.Join(orderRefFields, ",")
                } // параметры сортировки
            }
        } // [db_order] для вложенной сущности

        { // [fields] для вложенной сущности
            if fieldsOption != "" {
                fields := strings.Split(fieldsOption, ",")

                // Если наша сущность присутствует, то скопируем поля для под запроса
                for _, field := range fields {
                    if strings.HasPrefix(field, referenceField.GetTagName(options.NameFormat, true)+".") {
                        fieldName := strings.TrimPrefix(field, referenceField.GetTagName(options.NameFormat, true)+".")
                        outFields = append(outFields, fieldName)
                    }
                }

                // Добавит поля того ключа, через который ссылаемся
                if referenceField.Reference().ToKey() != nil {
                    // Если поля не фильтруются, то выводить все и добавлять поля ключа не нужно
                    if len(outFields) > 0 {
                        for _, field := range referenceField.Reference().ToKey().Fields() {
                            outFields = append(outFields, field.Name)
                        }
                    }
                } else {
                    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if referenceField.Reference().toKey != nil {}", []interface{}{referenceField.Reference()})
                }

                if len(outFields) > 0 {
                    queryOptionsOut[s.cfg.QueryOption.Fields] = strings.Join(outFields, ",")
                    // Подготовим map с полями, которые нужны
                    options.Fields, err = s.constructFieldsMap(requestID, options.Entity, outFields, options.NameFormat, options.IgnoreExtraField, false)
                    if err != nil {
                        return nil, err
                    }
                }
            }
        } // [fields] для вложенной сущности

        return options, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storage != nil && entity != nil && queryOptionsIn != nil && referenceField != nil && referenceField.Reference() != nil {}", []interface{}{s, entity, queryOptionsIn, referenceField}).PrintfError()
}

// constructFieldsMap сформировать набор полей для ограничения возвращаемых полей
func (s *Service) constructFieldsMap(requestID uint64, entity *_meta.Entity, fieldsName []string, nameFormat string, ignoreExtra bool, addRefFields bool) (fieldsMap _meta.FieldsMap, err error) {
    if s != nil && entity != nil {
        isRestrictFieldsTag := fieldsName != nil && len(fieldsName) > 0

        if isRestrictFieldsTag {
            var errDetail []string // ошибки агрегируем, чтобы потом отдать все сразу

            fieldsMap = make(_meta.FieldsMap, len(entity.StructFields)) // максимальное количество равно всем полям структуры

            for _, fieldName := range fieldsName {

                // Ищем поля с учетом формата имени поля
                if field := entity.FieldByTagName(nameFormat, fieldName); field != nil {

                    fieldsMap[field.Name] = field

                    // Если поле является ссылкой, то нужно добавить все поля этой ссылки, чтобы они выбирались из БД
                    if field.InternalType == _meta.FIELD_TYPE_ASSOCIATION || field.InternalType == _meta.FIELD_TYPE_COMPOSITION {
                        ref := field.Reference()
                        if ref != nil {
                            ref.AddFieldsToMap(&fieldsMap)
                        } else {
                            errDetail = append(errDetail, fmt.Sprintf("Entity '%s', Reference '%s' - empty 'Reference' pointer", entity.Name, field.Name))
                        }
                    }

                    // Если поле входит в состав ссылки, то нужно добавить эту ссылку как поле и все поля этой ссылки
                    if addRefFields {
                        for _, ref := range field.References() {
                            if ref != nil {
                                ref.AddFieldsToMap(&fieldsMap)
                            } else {
                                errDetail = append(errDetail, fmt.Sprintf("Entity '%s', Reference '%s' - empty 'Reference' pointer", entity.Name, field.Name))
                            }
                        }
                    }

                } else {

                    // не найденные поля игнорируем, если в них есть "." - это может относиться к вложенным сущностям
                    if !(ignoreExtra || strings.ContainsAny(fieldName, ".")) {
                        errDetail = append(errDetail, fmt.Sprintf("Entity '%s' has not have enabled field '%s', '%s'='%s'", entity.Name, fieldName, s.cfg.QueryOption.NameFormat, nameFormat))
                    }
                }
            }

            // Обработаем накопленные ошибки
            if len(errDetail) > 0 {
                myErr := _err.NewTyped(_err.ERR_ERROR, requestID, "Common error")
                myErr.Details = errDetail
                // вернем ожидаемый формат структуры
                if rowExpected, err := s.newRowAll(requestID, entity); err == nil {
                    myErr.Extra = rowExpected.PtrValue
                }
                //myErr.Extra, _, _ = s.newRowPtrRestrict(requestID, entity, nil) // вернем ожидаемый формат структуры
                return nil, myErr
            }

        } else {
            // Если нет ограничения на состав полей, то передаем все
            // TODO - копия снижает производительность. Проверить затраты
            fieldsMap = entity.StructFieldsMap()
        }

        return fieldsMap, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}
