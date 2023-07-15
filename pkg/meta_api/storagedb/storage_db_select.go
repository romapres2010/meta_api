package storagedb

import (
    "context"
    "fmt"
    "reflect"
    "time"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
    _sql "github.com/romapres2010/meta_api/pkg/common/sqlxx"

    storage "github.com/romapres2010/meta_api/pkg/meta_api/storageservice"
)

// Select извлечь данные из БД
func (s *Service) Select(ctx context.Context, requestID uint64, txExternalId uint64, rowsOut *_meta.Object, queryOptions storage.QueryOptions, key *_meta.Key, keyArgs ...interface{}) (exists bool, err error) {
    if s != nil && rowsOut != nil && rowsOut.Value != nil {

        _log.Debug("START: requestID, entityName", requestID, rowsOut.Entity.Name)

        var tic = time.Now()
        var sqlFull string
        var sqlArgs []interface{}
        var tx *_sql.Tx
        var db *_sql.DB
        var externalTx = txExternalId != 0
        _ = externalTx

        // На вход получаем только указатели на slice
        if rowsOut.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(rowsOut.ReflectValue).Kind() != reflect.Slice {
            return false, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "rowsOut.Val must be pointer to slice", []interface{}{rowsOut.ReflectValue.Kind().String(), reflect.Indirect(rowsOut.ReflectValue).Kind()}).PrintfError()
        }

        // Определить место хранения сущности
        if rowsOut.Entity.DbStorage.StorageName != "" {
            if db, err = s.GetDb(rowsOut.Entity.DbStorage.StorageName); err != nil {
                return false, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, fmt.Sprintf("Entity '%s' - 'db_storage.storage_name'='%s' was not exists", rowsOut.Entity.Name, rowsOut.Entity.DbStorage.StorageName)).PrintfError()
            }
        } else {
            return false, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, fmt.Sprintf("Entity '%s' - 'db_storage.storage_name' was empty", rowsOut.Entity.Name)).PrintfError()
        }

        // Сформировать SQL
        if sqlFull, sqlArgs, err = s.constructSqlSelect(requestID, rowsOut.Entity, rowsOut.Fields, queryOptions, true, key, keyArgs...); err != nil {
            return false, err
        }

        // При необходимости разобрать SQL
        if err = db.PreparexAddSql(sqlFull, true); err != nil {
            return false, err
        }

        if !externalTx { // работаем в контексте локальной транзакции
            // Транзакцию не начинать
        } else {
            // TODO добавить кеш внешних транзакций
            // tx = getTx
        }

        // Запросить данные
        err = db.Select(requestID, tx, sqlFull, rowsOut.Value, sqlArgs...)
        if err != nil {
            return false, err
        }

        rowCount := rowsOut.ReflectValue.Elem().Len()
        if rowCount > 0 {
            _log.Debug("SUCCESS: requestID, entityName, len, duration", requestID, rowsOut.Entity.Name, rowCount, time.Now().Sub(tic))
            return true, nil
        } else {
            _log.Debug("SUCCESS - NOT FOUND: requestID, entityName, len, duration", requestID, rowsOut.Entity.Name, rowCount, time.Now().Sub(tic))
            return false, nil
        }
    }
    return false, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil rowsOut != nil && rowsOut.Val != nil {}", []interface{}{s, rowsOut}).PrintfError()
}
