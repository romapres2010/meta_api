package storagedb

import (
    "fmt"
    "reflect"
    "strconv"
    "strings"
    "time"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
)

// constructSqlSelect сформировать sql для запроса на основании параметров внешнего запроса
func (s *Storage) constructSqlSelect(requestID uint64, entity *_meta.Entity, outFields _meta.FieldsMap, queryOptions _meta.QueryOptions, useDirectSql bool, key *_meta.Key, keyArgs ...interface{}) (sqlFull string, sqlArgs []interface{}, err error) {
    if s != nil && s.service != nil && entity != nil {
        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        var (
            tic       = time.Now()
            argCnt    = 1
            sqlFrom   string
            sqlColumn string
            sqlTable  string
            sqlWhere  = "WHERE 1=1"
            sqlOrder  string
            sqlLimit  string
            sqlOffset string
            columns   = make([]string, 0, len(entity.StructFields()))
            //var delimiter = s.service.cfg.QueryOption.Delimiter
            delimiterStart   = s.service.cfg.QueryOption.DelimiterStart
            delimiterEnd     = s.service.cfg.QueryOption.DelimiterEnd
            whereOption      = queryOptions[delimiterStart+s.service.cfg.QueryOption.DbWhere+delimiterEnd]
            orderOption      = queryOptions[delimiterStart+s.service.cfg.QueryOption.DbOrder+delimiterEnd]
            limitOption      = queryOptions[delimiterStart+s.service.cfg.QueryOption.DbLimit+delimiterEnd]
            offsetOption     = queryOptions[delimiterStart+s.service.cfg.QueryOption.DbOffset+delimiterEnd]
            nameFormatOption = queryOptions[delimiterStart+s.service.cfg.QueryOption.NameFormat+delimiterEnd]
            restrict         = outFields != nil && len(outFields) > 0
            directFrom       = useDirectSql && entity.DbStorage.DirectSqlSelect != ""
            parameterChar    string
        )

        switch s.dbCfg.DriverName {
        case "postgres", "pgx":
            parameterChar = "$"
        case "godror", "oracle":
            parameterChar = ":"
        default:
            parameterChar = "$"
        }

        // Если не задано, то формат берем из запроса, иначе "name"
        if nameFormatOption == "" {
            // по умолчанию в именах полей
            nameFormatOption = "name"
        }

        if entity.DbStorage.TableName == "" {
            err = _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' has not defined 'db.object_name'", entity.Name)).PrintfError()
            return "", nil, err
        }

        if directFrom {
            sqlTable = "(" + entity.DbStorage.DirectSqlSelect + ") AS " + entity.Name
        } else {
            if entity.DbStorage.SchemaName != "" {
                sqlTable = entity.DbStorage.SchemaName + "." + entity.DbStorage.TableName
            } else {
                sqlTable = entity.DbStorage.TableName
            }
        }

        { // SELECT clause
            // structFields содержит только поля, которые могут заполняться в структуре
            for _, field := range entity.StructFields() {
                // Если не заполнен DB - из БД не извлекать
                if field.Tag.Db != "" && field.Tag.Db != "-" && field.DbStorage.ColumnName != "" {

                    // Разрешено ли запрашивать поля
                    if field.Modify.RetrieveRestrict {
                        continue
                    }

                    // Ограничить поля определенным списком
                    if restrict {
                        if _, ok := outFields[field.Name]; !ok {
                            continue
                        }
                    }

                    // Имена в БД и в структуре могут отличаться
                    //columns = append(columns, strings.Join([]string{field.DbStorage.ColumnName, "as", field.Tag.Db}, " "))
                    columns = append(columns, field.DbStorage.ColumnName+" as \""+field.Tag.Db+"\"")
                    //columns = append(columns, field.DbStorage.ColumnName+" as '"+field.Tag.Db+"'")
                }
            }

            sqlColumn = strings.Join(columns, ", ")

            sqlFrom = strings.Join([]string{"SELECT", sqlColumn, "FROM", sqlTable}, " ")
        } // SELECT clause

        { // WHERE clause
            var wheres []string

            // Добавим условие поиска по ключу
            if keyArgs != nil && len(keyArgs) != 0 {
                if key != nil {

                    if len(key.Fields()) != len(keyArgs) {
                        return "", nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' Key '%s' - incorrect number of argument. Requed fields '%s'", entity.Name, key.Name, key.FieldsString()))
                    }

                    var wheresKey = make([]string, 0, len(key.Fields()))

                    // Добавим поля ключа в Where
                    for i, field := range key.Fields() {
                        keyFieldDbColumnName := field.DbStorage.ColumnName
                        if keyFieldDbColumnName != "" {
                            wheresKey = append(wheresKey, strings.Join([]string{keyFieldDbColumnName, "=", parameterChar, strconv.Itoa(argCnt)}, ""))
                            //sqlArgs = append(sqlArgs, keyArgs[i])
                            sqlArgs = append(sqlArgs, _meta.ArgToString(keyArgs[i]))
                            argCnt++
                        } else {
                            return "", nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' Key '%s' field '%s' - 'db.column_name' was not defined", entity.Name, key.Name, field.Name))
                        }
                    }

                    wheres = append(wheres, wheresKey...)

                    // Фиксированный блок из meta
                    if key.DbStorage.DirectSqlWhere != "" {
                        wheres = append(wheres, key.DbStorage.DirectSqlWhere)
                    }

                } else {
                    return "", nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' - Key was not defined", entity.Name))
                }
            } // Добавим условие поиска по ключу

            // Добавим условия поиска по остальным полям
            for fieldName, val := range queryOptions {
                if len(val) != 0 {
                    // все что не в [] трактуем как поля для дополнительной фильтрации запроса
                    if !(strings.ContainsAny(fieldName, delimiterStart) || strings.ContainsAny(fieldName, delimiterEnd)) {

                        if field := entity.FieldByTagName(nameFormatOption, fieldName); field == nil {
                            // не найденные поля игнорируем, только если в них есть "." - это может относиться к вложенным сущностям
                            if !strings.ContainsAny(fieldName, ".") {
                                return "", nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' has not have enabled field '%s' from '%s' list, '%s'='%s'", entity.Name, fieldName, s.service.cfg.QueryOption.DbWhere, s.service.cfg.QueryOption.NameFormat, nameFormatOption)).PrintfError()
                            } else {
                                continue
                            }
                        } else {
                            if field.DbStorage.ColumnName != "" {
                                wheres = append(wheres, strings.Join([]string{field.DbStorage.ColumnName, "=", parameterChar, strconv.Itoa(argCnt)}, ""))
                            } else {
                                return "", nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' field '%s' has not have 'db.column_name'", entity.Name, fieldName)).PrintfError()
                            }
                        }

                        sqlArgs = append(sqlArgs, val)
                        argCnt++
                    }
                }
            }

            // Фиксированный блок из meta
            if entity.DbStorage.DirectSqlWhere != "" {
                wheres = append(wheres, entity.DbStorage.DirectSqlWhere)
            }

            // Вставка из запроса
            if whereOption != "" {
                wheres = append(wheres, whereOption)
            }

            if len(wheres) > 0 {
                sqlWhere = sqlWhere + " and " + strings.Join(wheres, " and ")
            }

        } // WHERE clause

        { // ORDER BY clause
            if orderOption != "" {
                var orderFields = strings.Split(orderOption, ",")
                var orderDirection string
                var fieldName string
                var orders = make([]string, 0, len(orderFields))

                for _, orderField := range orderFields {

                    if strings.HasSuffix(orderField, "-") {
                        fieldName = strings.TrimSuffix(orderField, "-")
                        orderDirection = "desc"
                    } else if strings.HasSuffix(orderField, "+") {
                        fieldName = strings.TrimSuffix(orderField, "+")
                        orderDirection = "asc"
                    } else if strings.HasSuffix(orderField, " desc") {
                        fieldName = strings.TrimSuffix(orderField, " desc")
                        orderDirection = "desc"
                    } else if strings.HasSuffix(orderField, " asc") {
                        fieldName = strings.TrimSuffix(orderField, " asc")
                        orderDirection = "asc"
                    } else {
                        fieldName = orderField
                        orderDirection = "asc"
                    }

                    if field := entity.FieldByTagName(nameFormatOption, fieldName); field == nil {
                        // не найденные поля игнорируем, только если в них есть "." - это может относиться к вложенным сущностям
                        if !strings.ContainsAny(fieldName, ".") {
                            err = _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' has not have enabled field '%s' from '%s' list, '%s'='%s'", entity.Name, fieldName, s.service.cfg.QueryOption.DbOrder, s.service.cfg.QueryOption.NameFormat, nameFormatOption)).PrintfError()
                            return "", nil, err
                        }
                    } else {
                        if field.DbStorage.ColumnName != "" {
                            orders = append(orders, strings.Join([]string{field.DbStorage.ColumnName, orderDirection}, " "))
                            //} else if field.Tag.DbStorage != "" && field.Tag.DbStorage != "-" {
                            //	orders = append(orders, strings.Join([]string{field.Tag.DbStorage, orderDirection}, " "))
                        } else {
                            err = _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s' field '%s' has not have 'db.column_name'", entity.Name, fieldName)).PrintfError()
                            return "", nil, err
                        }
                    }

                }

                if len(orders) > 0 {
                    sqlOrder = strings.Join([]string{"ORDER BY", strings.Join(orders, ", ")}, " ")
                }
            }
        } // ORDER BY clause

        if limitOption != "" {
            sqlLimit = strings.Join([]string{"LIMIT", limitOption}, " ")
        }

        if offsetOption != "" {
            sqlOffset = strings.Join([]string{"OFFSET", offsetOption}, " ")
        }

        sqlFull = strings.Join([]string{sqlFrom, sqlWhere, sqlOrder, sqlOffset, sqlLimit}, " ")

        _log.Debug("SUCCESS: requestID, entityName, duration, sqlFull, args", requestID, entity.Name, time.Now().Sub(tic), sqlFull, sqlArgs)

        return sqlFull, sqlArgs, err
    }
    return "", nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.service != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}

// constructSqlInsertReturning сформировать sql для создания строки
func (s *Storage) constructSqlInsertReturning(requestID uint64, entity *_meta.Entity, inFields _meta.FieldsMap, returningFields _meta.FieldsMap) (sqlFull string, err error) {
    if s != nil && entity != nil {
        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        tic := time.Now()
        argCnt := 0
        sqlColumnReturning := ""
        sqlColumnInto := ""
        sqlValues := ""
        sqlTable := ""
        columnsReturning := make([]string, 0, len(entity.StructFields()))
        columnsInto := make([]string, 0, len(entity.StructFields()))
        columnsValues := make([]string, 0, len(entity.StructFields()))
        restrictIn := inFields != nil && len(inFields) > 0
        restrictReturning := returningFields != nil && len(returningFields) > 0
        parameterChar := "$"

        switch s.dbCfg.DriverName {
        case "postgres", "pgx":
            parameterChar = "$"
        case "godror", "oracle":
            parameterChar = ":"
        default:
            parameterChar = "$"
        }

        if entity.DbStorage.TableName == "" {
            return "", _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Entity '%s', does not defined 'db.table_name'", entity.Name)).PrintfError()
        }

        for _, field := range entity.StructFields() {
            if field.Tag.Db != "" && field.Tag.Db != "-" && field.DbStorage.ColumnName != "" {

                // Ограничить поля определенным списком
                if restrictReturning {
                    if _, ok := returningFields[field.Name]; ok {
                        // Имена в БД и в DB могут отличаться
                        //if field.Tag.Db != "" && field.Tag.Db != "-" {
                        columnsReturning = append(columnsReturning, strings.Join([]string{field.DbStorage.ColumnName, "as", field.Tag.Db}, " "))
                        //} else {
                        //	columnsReturning = append(columnsReturning, field.DbStorage.ColumnName)
                        //}
                    }
                } else {
                    // Имена в БД и в DB могут отличаться
                    //if field.Tag.Db != "" && field.Tag.Db != "-" {
                    columnsReturning = append(columnsReturning, strings.Join([]string{field.DbStorage.ColumnName, "as", field.Tag.Db}, " "))
                    //} else {
                    //	columnsReturning = append(columnsReturning, field.DbStorage.ColumnName)
                    //}
                }

                // Разрешено ли вставлять
                if field.Modify.CreateRestrict {
                    continue
                }

                // Ограничить поля определенным списком
                if restrictIn {
                    if _, ok := inFields[field.Name]; !ok {
                        continue
                    }
                }

                argCnt++
                columnsInto = append(columnsInto, field.DbStorage.ColumnName)
                columnsValues = append(columnsValues, strings.Join([]string{parameterChar, strconv.Itoa(argCnt)}, ""))
            }
        }

        sqlColumnInto = strings.Join(columnsInto, ", ")
        sqlColumnReturning = strings.Join(columnsReturning, ", ")
        sqlValues = strings.Join(columnsValues, ", ")

        if entity.DbStorage.SchemaName != "" {
            sqlTable = entity.DbStorage.SchemaName + "." + entity.DbStorage.TableName
        } else {
            sqlTable = entity.DbStorage.TableName
        }

        sqlFull = strings.Join([]string{"INSERT INTO ", sqlTable, " (", sqlColumnInto, ") VALUES (", sqlValues, ") RETURNING ", sqlColumnReturning}, "")

        _log.Debug("SUCCESS: requestID, entityName, duration, sqlFull", requestID, entity.Name, time.Now().Sub(tic), sqlFull)

        return sqlFull, err
    }
    return "", _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}

// constructSqlInsertArgs сформировать список аргументов вызова
func (s *Storage) constructSqlInsertArgs(requestID uint64, entity *_meta.Entity, inFields _meta.FieldsMap, rowInValue reflect.Value) (sqlArgs []interface{}, err error) {
    if s != nil && entity != nil {
        _log.Debug("START: requestID, entityName", requestID, entity.Name)

        tic := time.Now()
        restrict := inFields != nil && len(inFields) > 0

        sqlArgs = make([]any, 0, len(entity.StructFields()))

        for _, field := range entity.StructFields() { // TODO - заменить на отдельную map только с полями для обработки в БД (проверять на дубли? тогда не получиться для поля извлечь select ... AS ...)
            if field.Tag.Db != "" && field.Tag.Db != "-" && field.DbStorage.ColumnName != "" {

                // Разрешено ли вставлять поля
                if field.Modify.CreateRestrict {
                    continue
                }

                // Ограничить поля определенным списком
                if restrict {
                    if _, ok := inFields[field.Name]; !ok {
                        continue
                    }
                }

                if value, err := entity.FieldValuePtr(field, rowInValue); err != nil {
                    return nil, err
                } else {
                    sqlArgs = append(sqlArgs, value.Interface())
                }
            }
        }

        _log.Debug("SUCCESS: requestID, entityName, duration, sqlArgs", requestID, entity.Name, time.Now().Sub(tic), sqlArgs)

        return sqlArgs, err
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}
