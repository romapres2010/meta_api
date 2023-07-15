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

// Get извлечь данные из БД
func (s *Service) Get(ctx context.Context, requestID uint64, txExternalId uint64, rowOut *_meta.Object, queryOptions storage.QueryOptions, key *_meta.Key, keyArgs ...interface{}) (exists bool, err error) {
    if s != nil && rowOut != nil && rowOut.Value != nil {

        _log.Debug("START: requestID, entityName, keyArgs", requestID, rowOut.Entity.Name, keyArgs)

        var tic = time.Now()
        var sqlFull string
        var sqlArgs []interface{}
        var tx *_sql.Tx
        var db *_sql.DB
        var externalTx = txExternalId != 0
        _ = externalTx

        // На вход получаем только указатели на struct
        if rowOut.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(rowOut.ReflectValue).Kind() != reflect.Struct {
            return false, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "rowOut must be pointer to struct", []interface{}{rowOut.ReflectValue.Kind().String(), reflect.Indirect(rowOut.ReflectValue).Kind()}).PrintfError()
        }

        // Определить место хранения сущности
        if rowOut.Entity.DbStorage.StorageName != "" {
            if db, err = s.GetDb(rowOut.Entity.DbStorage.StorageName); err != nil {
                return false, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, fmt.Sprintf("Entity '%s' - 'db_storage.storage_name'='%s' was not exists", rowOut.Entity.Name, rowOut.Entity.DbStorage.StorageName)).PrintfError()
            }
        } else {
            return false, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, fmt.Sprintf("Entity '%s' - 'db_storage.storage_name' was empty", rowOut.Entity.Name)).PrintfError()
        }

        if len(keyArgs) == 0 {
            return false, nil
        }

        // Сформировать SQL
        if sqlFull, sqlArgs, err = s.constructSqlSelect(requestID, rowOut.Entity, rowOut.Fields, queryOptions, true, key, keyArgs...); err != nil {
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
        exists, err = db.Get(requestID, tx, sqlFull, rowOut.Value, sqlArgs...)
        if err != nil {
            return false, err
        }

        _log.Debug("SUCCESS: requestID, entityName, exists, duration", requestID, rowOut.Entity.Name, exists, time.Now().Sub(tic))

        return exists, nil
    }
    return false, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && rowOut != nil && rowOut.Val != nil {}", []interface{}{s, rowOut}).PrintfError()
}
