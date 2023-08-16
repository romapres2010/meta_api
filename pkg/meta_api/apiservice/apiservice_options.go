package apiservice

import (
    "fmt"
    "strconv"
    "strings"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
)

//type QueryOptionsParse2 struct {
//    QueryOptions     _meta.QueryOptions // опции переданные через запрос
//    Entity           *_meta.Entity      // Обрабатываемая сущность
//    FromEntity       *_meta.Entity      // Сущность из которой конвертировать
//    Fields           _meta.FieldsMap    // Ограничение на обрабатываемые поля
//    FromEntityName   string             // Имя входной сущности
//    UseCache         bool               // принудительно считать из внешнего источника
//    EmbedError       bool               // встраивать отдельные типы некритичных ошибок в текст ответа
//    Validate         bool               // проверка данных
//    IgnoreExtraField bool               // игнорировать лишние поля в json
//    CascadeUp        int                // сколько уровней вверх
//    CascadeDown      int                // сколько уровней вниз
//    TxExternal       uint64             // идентификатор внешней транзакции
//    NameFormat       string             // формат именования полей в URL запроса
//    OutFormat        string             // формат вывода результата 'json', 'yaml', 'xml', 'xsl'
//    OutTrace         bool               // вывод трассировки
//    MultiRow         bool               // признак многострочной обработки
//    StaticFiltering  bool               // признак статической фильтрации
//    FilterCode       string             // правила фильтрации текущего объекта
//    FilterCodeMap    map[string]string  // правила фильтрации вложенных Composition
//}
//
//func (qopt *QueryOptionsParse2) prepareProcessOptions() (popt *_meta.Options, err error) {
//    if qopt != nil {
//        popt = &_meta.Options{}
//
//        //popt.Entity = qopt.Entity
//        popt.TxExternal = qopt.TxExternal
//        popt.UseCache = qopt.UseCache
//        popt.EmbedError = qopt.EmbedError
//        popt.Validate = qopt.Validate
//        popt.OutTrace = qopt.OutTrace
//        popt.MultiRow = qopt.MultiRow
//        popt.Fields = qopt.Fields
//        popt.StaticFiltering = qopt.StaticFiltering
//
//        { // Обработаем дополнительные условия фильтрации текущей сущности
//            if qopt.FilterCode != "" {
//                filterCodeFull := "filter(" + qopt.Entity.Name + ", {" + qopt.FilterCode + "})"
//
//                // Создадим и инициируем выражение фильтрации
//                popt.FilterExpr, err = _meta.NewExpr(qopt.Entity, nil, _meta.STATUS_ENABLED, "Filter inside get", _meta.EXPR_FILTER, _meta.EXPR_ACTION_INSIDE_GET, filterCodeFull, nil, true)
//                if err != nil {
//                    return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - error prepare filter rule filterCodeFull='%s'", qopt.Entity.Name, filterCodeFull)).PrintfError()
//                }
//            }
//        } // Обработаем дополнительные условия фильтрации текущей сущности
//
//        { // Обработаем дополнительные условия фильтрации Composition
//            for compositionName, filterCode := range qopt.FilterCodeMap {
//                if composition := qopt.Entity.GetComposition(compositionName); composition != nil {
//
//                    filterCodeFull := "filter(" + composition.Field().Name + ", {" + filterCode + "})"
//
//                    // Создадим и инициируем выражение фильтрации
//                    expr, err := _meta.NewExpr(composition.Entity(), composition.Field(), _meta.STATUS_ENABLED, "Filter post get Composition '"+compositionName+"'", _meta.EXPR_FILTER, _meta.EXPR_ACTION_POST_GET, filterCodeFull, []string{composition.Field().Name}, true)
//                    if err != nil {
//                        return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - error prepare filter rule for Composition '%s', filterCode='%s'", qopt.Entity.Name, compositionName, filterCodeFull)).PrintfError()
//                    }
//
//                    if popt.FilterRefExprs == nil {
//                        popt.FilterRefExprs = make(map[*_meta.Reference]*_meta.Expr)
//                    }
//
//                    popt.FilterRefExprs[composition] = expr
//                }
//            }
//        } // Обработаем дополнительные условия фильтрации Composition
//
//        return popt, nil
//    }
//    return nil, nil
//}

func (s *Service) parseQueryOptions(requestID uint64, entity *_meta.Entity, referenceField *_meta.Field, queryOptions _meta.QueryOptions) (opt *_meta.Options, err error) {
    if s != nil && entity != nil && queryOptions != nil {

        var (
            referenceName        string
            delimiterStart       = s.cfg.QueryOption.DelimiterStart
            delimiterEnd         = s.cfg.QueryOption.DelimiterEnd
            delimiterStartFilter = s.cfg.QueryOption.DelimiterStartFilter
            cascadeUpOption      = queryOptions[s.cfg.QueryOption.CascadeUpFull]   // сколько уровней вверх по FK
            cascadeDownOption    = queryOptions[s.cfg.QueryOption.CascadeDownFull] // сколько уровней вниз по FK
            fromEntityOption     = queryOptions[s.cfg.QueryOption.FromEntityFull]  // имя входной сущности
            dbWhereOption        = queryOptions[s.cfg.QueryOption.DbWhereFull]
            dbLimitOption        = queryOptions[s.cfg.QueryOption.DbLimitFull]
            dbOffsetOption       = queryOptions[s.cfg.QueryOption.DbOffsetFull]
        )

        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        opt = &_meta.Options{}
        opt.Entity = entity
        opt.QueryOptions = queryOptions

        { // Создаем копию опций для reference, в которой выполним подмену части значений
            opt.QueryOptionsDown = make(_meta.QueryOptions)

            { // Часть глобальных параметров пробросить в QueryOptionsDown
                if val, ok := queryOptions[s.cfg.QueryOption.UseCacheFull]; ok {
                    opt.QueryOptionsDown[s.cfg.QueryOption.UseCacheFull] = val
                }
                if val, ok := queryOptions[s.cfg.QueryOption.EmbedErrorFull]; ok {
                    opt.QueryOptionsDown[s.cfg.QueryOption.EmbedErrorFull] = val
                }
                if val, ok := queryOptions[s.cfg.QueryOption.ValidateFull]; ok {
                    opt.QueryOptionsDown[s.cfg.QueryOption.ValidateFull] = val
                }
                if val, ok := queryOptions[s.cfg.QueryOption.IgnoreExtraFieldFull]; ok {
                    opt.QueryOptionsDown[s.cfg.QueryOption.IgnoreExtraFieldFull] = val
                }
                if val, ok := queryOptions[s.cfg.QueryOption.TxExternalFull]; ok {
                    opt.QueryOptionsDown[s.cfg.QueryOption.TxExternalFull] = val
                }
                if val, ok := queryOptions[s.cfg.QueryOption.NameFormatFull]; ok {
                    opt.QueryOptionsDown[s.cfg.QueryOption.NameFormatFull] = val
                }
                if val, ok := queryOptions[s.cfg.QueryOption.OutFormatFull]; ok {
                    opt.QueryOptionsDown[s.cfg.QueryOption.OutFormatFull] = val
                }
                if val, ok := queryOptions[s.cfg.QueryOption.OutTraceFull]; ok {
                    opt.QueryOptionsDown[s.cfg.QueryOption.OutTraceFull] = val
                }
                if val, ok := queryOptions[s.cfg.QueryOption.StaticFilteringFull]; ok {
                    opt.QueryOptionsDown[s.cfg.QueryOption.StaticFilteringFull] = val
                }
            } // Часть глобальных параметров пробросить в queryOptionsOut
        } // Создаем копию опций, в которой выполним подмену части значений

        if fromEntityOption != "" {
            if opt.FromEntity = s.getEntityUnsafe(fromEntityOption); opt.Entity == nil {
                return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - '%s'='%s' does not exists", entity.Name, s.cfg.QueryOption.FromEntity, fromEntityOption)).PrintfError()
            }
        }

        // Разберем базовые опции
        if err := s.parseQueryOptionsGlobal(requestID, queryOptions, opt); err != nil {
            return nil, err
        }

        // сколько уровней вверх по FK
        if cascadeUpOption != "" {
            if opt.CascadeUp, err = strconv.Atoi(cascadeUpOption); err != nil {
                return nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Query parameter '%s' is incorrect integer '%s'", s.cfg.QueryOption.CascadeUp, cascadeUpOption))
            }
        }

        // сколько уровней вниз по FK
        if cascadeDownOption != "" {
            if opt.CascadeDown, err = strconv.Atoi(cascadeDownOption); err != nil {
                return nil, _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Query parameter '%s' is incorrect integer '%s'", s.cfg.QueryOption.CascadeDown, cascadeDownOption))
            }
        }

        // Имя ссылочного поля с "." на конце. Для корня - пустой referenceField - это будет ''
        if referenceField != nil {
            referenceName = referenceField.GetTagName(opt.NameFormat, true) + "."
        } else {
            referenceName = ""
        }

        { // [fields] Сформируем ограничение на поля
            var outFields []string
            var outFieldsDown []string // поля для проброса в reference

            // фильтрация список полей в ответе
            fieldsOption, ok := queryOptions[s.cfg.QueryOption.FieldsFull]
            if ok {
                // Если в запросе есть квалификатор [fields], но в нем пусто, то выводим только PK поля
                if fieldsOption != "" {
                    fields := strings.Split(fieldsOption, ",")

                    for _, field := range fields {
                        fieldName := strings.TrimPrefix(field, referenceName)
                        if strings.ContainsAny(fieldName, ".") {
                            outFieldsDown = append(outFieldsDown, fieldName) // пробросим в reference
                        } else {
                            outFields = append(outFields, fieldName) // наверное, наше поле
                        }
                    }

                    // Добавить поля того ключа, через который ссылаемся
                    if referenceField != nil {
                        if referenceField.Reference().ToKey() != nil {
                            // Если поля не фильтруются, то выводить все и добавлять поля ключа не нужно
                            if len(outFields) > 0 {
                                for _, field := range referenceField.Reference().ToKey().Fields() {
                                    outFieldsDown = append(outFieldsDown, field.Name)
                                }
                            }
                        } else {
                            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if referenceField.Reference().toKey != nil {}", []interface{}{referenceField.Reference()})
                        }
                    }

                } else {
                    // Если пусто, то будут выбраны поля PK
                    outFields = opt.Entity.PKFieldsName() // Только поля первичного ключа
                }
            } else {
                // Если нет квалификатора [fields], то все поля без ограничений
                outFields = nil
            }

            if len(outFields) > 0 {
                // Подготовим map с полями, которые нужны
                opt.Fields, err = s.constructFieldsMap(requestID, opt.Entity, outFields, opt.NameFormat, opt.IgnoreExtraField, false)
                if err != nil {
                    return nil, err
                }
            }

            if len(outFieldsDown) > 0 {
                opt.QueryOptionsDown[s.cfg.QueryOption.FieldsFull] = strings.Join(outFieldsDown, ",") // Пробросить в reference
            }
        } // [fields] Сформируем ограничение на поля

        { // Опции для БД

            opt.DbWhere = dbWhereOption
            opt.DbLimit = dbLimitOption
            opt.DbOffset = dbOffsetOption

            { // [db_order]
                var orderFields []string
                var orderFieldsDown []string

                orderOption := queryOptions[s.cfg.QueryOption.DbOrderFull] // правила сортировки
                if orderOption != "" {

                    fields := strings.Split(orderOption, ",")

                    for _, field := range fields {
                        fieldName := strings.TrimPrefix(field, referenceName)
                        if strings.ContainsAny(fieldName, ".") {
                            orderFieldsDown = append(orderFieldsDown, fieldName) // пробросим в reference
                        } else {
                            orderFields = append(orderFields, fieldName) // наверное, наше поле
                        }
                    }

                    if len(orderFields) > 0 {
                        opt.DbOrder = strings.Join(orderFields, ",")
                    }

                    if len(orderFieldsDown) > 0 {
                        opt.QueryOptionsDown[s.cfg.QueryOption.DbOrderFull] = strings.Join(orderFieldsDown, ",") // Пробросить в reference
                    }
                }
            } // [db_order]

        } // Опции для БД

        { // Условия поиска по полям
            for optName, optVal := range queryOptions {
                if len(optVal) != 0 {

                    // все что не в [] трактуем как поля для дополнительной фильтрации запроса
                    if !(strings.ContainsAny(optName, delimiterStart) || strings.ContainsAny(optName, delimiterEnd)) {

                        fieldName := strings.TrimPrefix(optName, referenceName)
                        if strings.ContainsAny(fieldName, ".") {
                            opt.QueryOptionsDown[fieldName] = optVal
                        } else {
                            // Наверное, наше поле - далее проверим
                            if opt.DbFieldsWhere == nil {
                                opt.DbFieldsWhere = make(map[string]string)
                            }
                            opt.DbFieldsWhere[fieldName] = optVal
                        }
                    }
                }
            }
        } // Условия поиска по полям

        { // Сформируем правила фильтрации Composition
            for optName, optVal := range queryOptions {
                if len(optVal) != 0 {
                    // Если поле начинается с '[filter', то трактуем как доп параметры фильтрации Composition
                    if strings.HasPrefix(optName, delimiterStartFilter) {

                        // Имя композиции, может быть иерархическим - сформируем смысловую часть
                        compositionName := strings.TrimSuffix(strings.TrimPrefix(optName, delimiterStartFilter), delimiterEnd)

                        if compositionName != "" {

                            // Через "." после [filter указываются правила фильтрации на Composition
                            compositionName = strings.TrimPrefix(compositionName, ".")
                            compositionName = strings.TrimPrefix(compositionName, referenceName)

                            if compositionName == "" {
                                // Если после "." ни чего нет, то это означает фильтрацию текущего объекта
                                filterCodeFull := "filter(" + opt.Entity.Name + ", {" + optVal + "})"

                                // Создадим и инициируем выражение фильтрации
                                opt.FilterExpr, err = _meta.NewExpr(opt.Entity, nil, _meta.STATUS_ENABLED, "Filter inside get", _meta.EXPR_FILTER, _meta.EXPR_ACTION_INSIDE_GET, filterCodeFull, nil, true)
                                if err != nil {
                                    return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - error prepare filter rule filterCodeFull='%s'", opt.Entity.Name, filterCodeFull)).PrintfError()
                                }

                            } else if !strings.ContainsAny(compositionName, ".") {

                                // Если точки нет - то проверяем Composition текущей сущности, иначе это относится к подчиненным объектам
                                if composition := opt.Entity.GetComposition(compositionName); composition != nil {

                                    filterCodeFull := "filter(" + composition.Field().Name + ", {" + optVal + "})"

                                    // Создадим и инициируем выражение фильтрации
                                    expr, err := _meta.NewExpr(composition.Entity(), composition.Field(), _meta.STATUS_ENABLED, "Filter post get Composition '"+compositionName+"'", _meta.EXPR_FILTER, _meta.EXPR_ACTION_POST_GET, filterCodeFull, []string{composition.Field().Name}, true)
                                    if err != nil {
                                        return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' - error prepare filter rule for Composition '%s', filterCode='%s'", opt.Entity.Name, compositionName, filterCodeFull)).PrintfError()
                                    }

                                    if opt.FilterRefExprs == nil {
                                        opt.FilterRefExprs = make(map[*_meta.Reference]*_meta.Expr)
                                    }

                                    opt.FilterRefExprs[composition] = expr

                                } else {
                                    // Не существует такой Composition
                                    return nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - does not have Composition with name '%s', urlOption='%s=%s'", entity.Name, compositionName, optName, optVal)).PrintfError()
                                }
                            } else {
                                // относится к подчиненным объектам - пробросим через рекурсию на уровень ниже
                                optFilterName := delimiterStartFilter + "." + compositionName + delimiterEnd // Сформируем правила для фильтрации
                                opt.QueryOptionsDown[optFilterName] = optVal
                            }
                        }
                    }
                }
            }
        } // Сформируем правила фильтрации Composition

        return opt, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil && queryOptions != nil {}", []interface{}{s, entity, queryOptions}).PrintfError()
}

func (s *Service) parseQueryOptionsGlobal(requestID uint64, queryOptions _meta.QueryOptions, opt *_meta.Options) (err error) {
    if s != nil && s.storageMap != nil && queryOptions != nil {

        var (
            skipCacheOption       = queryOptions[s.cfg.QueryOption.SkipCacheFull]        // принудительно считать из внешнего источника
            useCacheOption        = queryOptions[s.cfg.QueryOption.UseCacheFull]         // принудительно использовать кеширование - имеет приоритет над skip_cache
            embedErrorOption      = queryOptions[s.cfg.QueryOption.EmbedErrorFull]       // встраивать отдельные типы некритичных ошибок в текст ответа
            validateOption        = queryOptions[s.cfg.QueryOption.ValidateFull]         // выполнять валидация данных
            txExternalOption      = queryOptions[s.cfg.QueryOption.TxExternalFull]       // идентификатор внешней транзакции
            ignoreExtraField      = queryOptions[s.cfg.QueryOption.IgnoreExtraFieldFull] // игнорировать лишние поля в параметрах запроса
            nameFormatOption      = queryOptions[s.cfg.QueryOption.NameFormatFull]       // формат именования полей в параметрах запроса 'json', 'yaml', 'xml', 'xsl', 'name'
            outFormatOption       = queryOptions[s.cfg.QueryOption.OutFormatFull]        // формат вывода результата 'json', 'yaml', 'xml', 'xsl'
            outTraceOption        = queryOptions[s.cfg.QueryOption.OutTraceFull]         // вывод трассировки
            multiRowOption        = queryOptions[s.cfg.QueryOption.MultiRowFull]         // признак многострочной обработки
            staticFilteringOption = queryOptions[s.cfg.QueryOption.StaticFilteringFull]  // признак статической фильтрации
        )

        _log.Debug("START: requestID", requestID)

        { // формат в котором заданы поля
            // Если не задано, то формат берем из запроса, иначе "name"
            if nameFormatOption == "" {
                nameFormatOption = "name" // по умолчанию в именах полей
            }

            switch nameFormatOption {
            case "json", "xml", "yaml", "xls", "name":
                opt.NameFormat = nameFormatOption
            default:
                return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, fmt.Sprintf("Allowed only query parameter '%s'='json', 'yaml', 'xml', 'xsl', 'name'", s.cfg.QueryOption.NameFormat)).PrintfError()
            }
        } // формат в котором заданы поля

        { // формат вывода результата
            switch outFormatOption {
            case "json", "xml", "yaml", "xls":
                opt.OutFormat = outFormatOption
            default:
                return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, fmt.Sprintf("Allowed only query parameter '%s'='json', 'yaml', 'xml', 'xsl'", s.cfg.QueryOption.OutFormat)).PrintfError()
            }
        } // формат вывода результата

        // Кеширование может быть запрещено на уровне отдельного запроса или для сущности в целом, принудительно включение кеширование для отдельного запроса имеет приоритет
        opt.UseCache = !(skipCacheOption == "true" || opt.Entity.SkipCache) || useCacheOption == "true"

        opt.IgnoreExtraField = ignoreExtraField == "true"

        opt.EmbedError = embedErrorOption == "true"

        opt.MultiRow = multiRowOption == "true"

        opt.StaticFiltering = staticFilteringOption == "true"

        opt.OutTrace = outTraceOption == "true"

        opt.Validate = validateOption == "true" // валидация по умолчанию выключена

        // идентификатор внешней транзакции
        if txExternalOption != "" {
            if opt.TxExternal, err = strconv.ParseUint(txExternalOption, 10, 64); err != nil {
                return _err.WithCauseTyped(_err.ERR_ERROR, requestID, err, fmt.Sprintf("Query parameter '%s' is incorrect uinteger '%s'", s.cfg.QueryOption.TxExternal, txExternalOption))
            }
        }

        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && queryOptions != nil {}", []interface{}{s, queryOptions}).PrintfError()
}

//
//// parseQueryOptionsReference2 - сформировать опции запроса для каскадного вызова
//func (s *Service) parseQueryOptionsReference2(ctx context.Context, requestID uint64, referenceEntity *_meta.Entity, referenceField *_meta.Field, queryOptionsIn _meta.QueryOptions) (qopt *QueryOptionsParse2, popt *_meta.Options, err error) {
//    if s != nil && s.storageMap != nil && referenceEntity != nil && queryOptionsIn != nil && referenceField != nil && referenceField.Reference() != nil {
//
//        var (
//            queryOptionsOut      = make(_meta.QueryOptions)
//            delimiterStart       = s.cfg.QueryOption.DelimiterStart
//            delimiterEnd         = s.cfg.QueryOption.DelimiterEnd
//            delimiterStartFilter = s.cfg.QueryOption.DelimiterStartFilter
//            fieldsOption         = queryOptionsIn[s.cfg.QueryOption.FieldsFull]  // список полей
//            orderOption          = queryOptionsIn[s.cfg.QueryOption.DbOrderFull] // правила сортировки
//        )
//
//        qopt = &QueryOptionsParse2{}
//        qopt.Entity = referenceEntity
//        qopt.QueryOptions = queryOptionsOut
//
//        _log.Debug("START: requestID, entityName", requestID, referenceEntity.Name)
//
//        // Разберем базовые опции
//        // TODO - перепроектировать передачу опций
//        //if err := s.parseQueryOptionsGlobal(requestID, queryOptionsIn, qopt); err != nil {
//        //    return nil, nil, err
//        //}
//
//        { // Часть глобальных параметров пробросить в queryOptionsOut
//            // TODO - перепроектировать
//            if val, ok := queryOptionsIn[s.cfg.QueryOption.UseCacheFull]; ok {
//                queryOptionsOut[s.cfg.QueryOption.UseCacheFull] = val
//            }
//            if val, ok := queryOptionsIn[s.cfg.QueryOption.EmbedErrorFull]; ok {
//                queryOptionsOut[s.cfg.QueryOption.EmbedErrorFull] = val
//            }
//            if val, ok := queryOptionsIn[s.cfg.QueryOption.ValidateFull]; ok {
//                queryOptionsOut[s.cfg.QueryOption.ValidateFull] = val
//            }
//            if val, ok := queryOptionsIn[s.cfg.QueryOption.IgnoreExtraFieldFull]; ok {
//                queryOptionsOut[s.cfg.QueryOption.IgnoreExtraFieldFull] = val
//            }
//            if val, ok := queryOptionsIn[s.cfg.QueryOption.TxExternalFull]; ok {
//                queryOptionsOut[s.cfg.QueryOption.TxExternalFull] = val
//            }
//            if val, ok := queryOptionsIn[s.cfg.QueryOption.NameFormatFull]; ok {
//                queryOptionsOut[s.cfg.QueryOption.NameFormatFull] = val
//            }
//            if val, ok := queryOptionsIn[s.cfg.QueryOption.OutFormatFull]; ok {
//                queryOptionsOut[s.cfg.QueryOption.OutFormatFull] = val
//            }
//            if val, ok := queryOptionsIn[s.cfg.QueryOption.OutTraceFull]; ok {
//                queryOptionsOut[s.cfg.QueryOption.OutTraceFull] = val
//            }
//            if val, ok := queryOptionsIn[s.cfg.QueryOption.StaticFilteringFull]; ok {
//                queryOptionsOut[s.cfg.QueryOption.StaticFilteringFull] = val
//            }
//        } // Часть глобальных параметров пробросить в queryOptionsOut
//
//        if referenceField.Reference().ToEntity() != referenceEntity {
//            return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if referenceField.Reference().toEntity != referenceEntity {}", []interface{}{referenceField.Reference().ToEntity(), referenceEntity})
//        }
//
//        // Имя ссылочного поля с "." на конце
//        referenceFieldName := referenceField.GetTagName(qopt.NameFormat, true) + "."
//
//        { // [db_order] для вложенной сущности
//            if orderOption != "" {
//                orderFields := strings.Split(orderOption, ",")
//                var orderRefFields []string
//                for _, orderField := range orderFields {
//                    // Если наша сущность присутствует, то скопируем сортировку для под запроса
//                    if strings.HasPrefix(orderField, referenceFieldName) {
//                        fieldName := strings.TrimPrefix(orderField, referenceFieldName)
//                        orderRefFields = append(orderRefFields, fieldName)
//                    }
//                }
//                if len(orderRefFields) > 0 {
//                    queryOptionsOut[s.cfg.QueryOption.DbOrderFull] = strings.Join(orderRefFields, ",")
//                } // параметры сортировки
//            }
//        } // [db_order] для вложенной сущности
//
//        { // [fields] для вложенной сущности
//            if fieldsOption != "" {
//                var outFields []string
//                fields := strings.Split(fieldsOption, ",")
//
//                // Если наша сущность присутствует, то скопируем поля для под запроса
//                for _, field := range fields {
//                    if strings.HasPrefix(field, referenceFieldName) {
//                        fieldName := strings.TrimPrefix(field, referenceFieldName)
//                        outFields = append(outFields, fieldName)
//                    }
//                }
//
//                // Добавит поля того ключа, через который ссылаемся
//                if referenceField.Reference().ToKey() != nil {
//                    // Если поля не фильтруются, то выводить все и добавлять поля ключа не нужно
//                    if len(outFields) > 0 {
//                        for _, field := range referenceField.Reference().ToKey().Fields() {
//                            outFields = append(outFields, field.Name)
//                        }
//                    }
//                } else {
//                    return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if referenceField.Reference().toKey != nil {}", []interface{}{referenceField.Reference()})
//                }
//
//                if len(outFields) > 0 {
//                    queryOptionsOut[s.cfg.QueryOption.FieldsFull] = strings.Join(outFields, ",")
//                    // Подготовим map с полями, которые нужны
//                    qopt.Fields, err = s.constructFieldsMap(requestID, qopt.Entity, outFields, qopt.NameFormat, qopt.IgnoreExtraField, false)
//                    if err != nil {
//                        return nil, nil, err
//                    }
//                }
//            }
//        } // [fields] для вложенной сущности
//
//        { // Добавим условия поиска по остальным полям для вложенной сущности
//            for optName, optVal := range queryOptionsIn {
//                if len(optVal) != 0 {
//                    // все что не в [] трактуем как поля для дополнительной фильтрации запроса
//                    if !(strings.ContainsAny(optName, delimiterStart) || strings.ContainsAny(optName, delimiterEnd)) {
//
//                        // Если имя ссылочного поля присутствует, то скопируем поля для под запроса
//                        if strings.HasPrefix(optName, referenceFieldName) {
//                            fieldName := strings.TrimPrefix(optName, referenceFieldName)
//                            queryOptionsOut[fieldName] = optVal
//                        }
//                    }
//                }
//            }
//        } // Добавим условия поиска по остальным полям для вложенной сущности
//
//        { // Сформируем правила фильтрации Composition
//            for optName, optVal := range queryOptionsIn {
//                if len(optVal) != 0 {
//                    // Если поле начинается с [filter, то трактуем как доп параметры фильтрации Composition
//                    if strings.HasPrefix(optName, delimiterStartFilter) {
//
//                        // Имя композиции, может быть иерархическим - сформируем смысловую часть
//                        compositionName := strings.TrimSuffix(strings.TrimPrefix(optName, delimiterStartFilter), delimiterEnd)
//
//                        if compositionName != "" {
//
//                            // Через "." после [filter указываются правила фильтрации на Composition
//                            compositionName = strings.TrimPrefix(compositionName, ".")
//
//                            // Если точка есть - то проверяем Composition текущей сущности и формируем правила фильтрации для подчиненных
//                            if strings.ContainsAny(compositionName, ".") {
//
//                                // Если имя ссылочного поля присутствует, то скопируем правила фильтрации для под запроса
//                                if strings.HasPrefix(compositionName, referenceFieldName) {
//                                    compositionName = strings.TrimPrefix(compositionName, referenceFieldName)
//
//                                    if compositionName == "" {
//                                        // Если после "." ни чего нет, то это означает фильтрацию текущего объекта
//                                        qopt.FilterCode = optVal
//
//                                    } else if !strings.ContainsAny(compositionName, ".") {
//                                        // Если точки нет - то проверяем Composition текущей сущности, иначе это относится к подчиненным объектам
//                                        // TODO - выделить общую часть из parseQueryOptionsReference
//                                        if qopt.Entity.GetComposition(compositionName) != nil {
//                                            // Сохраним код фильтрации Composition
//                                            if qopt.FilterCodeMap == nil {
//                                                qopt.FilterCodeMap = make(map[string]string)
//                                            }
//                                            qopt.FilterCodeMap[compositionName] = optVal
//                                        } else {
//                                            // Не существует такой Composition
//                                            return nil, nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - does not have Composition with name '%s', urlOption='%s=%s'", referenceEntity.Name, compositionName, optName, optVal)).PrintfError()
//                                        }
//                                        // TODO - выделить общую часть из parseQueryOptionsReference
//                                    } else {
//                                        // относится к подчиненным объектам - пробросим через рекурсию на уровень ниже
//                                        optFilterName := delimiterStartFilter + "." + compositionName + delimiterEnd // Сформируем правила для фильтрации
//                                        queryOptionsOut[optFilterName] = optVal
//                                    }
//                                }
//                            }
//                        }
//                    }
//                }
//            }
//        } // Сформируем правила фильтрации Composition
//
//        if popt, err = qopt.prepareProcessOptions(); err != nil {
//            return nil, nil, err
//        }
//
//        return qopt, popt, nil
//    }
//    return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.storageMap != nil && referenceEntity != nil && queryOptionsIn != nil && referenceField != nil && referenceField.Reference() != nil {}", []interface{}{s, referenceEntity, queryOptionsIn, referenceField}).PrintfError()
//}

// constructFieldsMap сформировать набор полей для ограничения возвращаемых полей
func (s *Service) constructFieldsMap(requestID uint64, entity *_meta.Entity, fieldsName []string, nameFormat string, ignoreExtra bool, addRefFields bool) (fieldsMap _meta.FieldsMap, err error) {
    if s != nil && entity != nil {
        isRestrictFieldsTag := fieldsName != nil && len(fieldsName) > 0

        if isRestrictFieldsTag {
            var errDetail []string // ошибки агрегируем, чтобы потом отдать все сразу

            fieldsMap = make(_meta.FieldsMap, len(entity.StructFields())) // максимальное количество равно всем полям структуры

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
                if rowExpected, err := s.newRowAll(requestID, entity, nil); err == nil {
                    //myErr.Extra = rowExpected.PtrValue
                    myErr.Extra = rowExpected.Value
                }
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
