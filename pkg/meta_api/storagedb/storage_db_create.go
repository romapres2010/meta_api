package storagedb

import (
    "context"
    "reflect"
    "time"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
    _sql "github.com/romapres2010/meta_api/pkg/common/sqlxx"
)

// Create создать строку в БД
func (s *Storage) Create(ctx context.Context, requestID uint64, txExternalId uint64, rowIn *_meta.Object, rowOut *_meta.Object) (err error) {
    if s != nil && s.db != nil && rowIn != nil && rowOut != nil && rowIn.Value != nil && rowOut.Value != nil {

        _log.Debug("START: requestID, entityName", requestID, rowIn.Entity.Name)

        var tic = time.Now()
        var sqlFull string
        var sqlArgs []interface{}
        var tx *_sql.Tx
        //var db *_sql.DB
        var externalTx = txExternalId != 0

        // На вход получаем только указатели на struct
        if rowIn.RV.Kind() != reflect.Ptr || reflect.Indirect(rowIn.RV).Kind() != reflect.Struct {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "rowIn.Val must be pointer to struct", []interface{}{rowIn.RV.Kind().String(), reflect.Indirect(rowIn.RV).Kind()}).PrintfError()
        }

        // На вход получаем только указатели на struct
        if rowOut.RV.Kind() != reflect.Ptr || reflect.Indirect(rowOut.RV).Kind() != reflect.Struct {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "rowOut.Val must be pointer to struct", []interface{}{rowOut.RV.Kind().String(), reflect.Indirect(rowOut.RV).Kind()}).PrintfError()
        }

        // Сформировать SQL
        // TODO - добавить кеширование SQL по списку полей запроса и ответа
        if sqlFull, err = s.constructSqlInsertReturning(requestID, rowIn.Entity, rowIn.Fields, rowOut.Fields); err != nil {
            return err
        }

        // Сформировать список аргументов вызова
        //if sqlArgs, err = s.constructSqlInsertArgs(requestID, rowIn.Entity, rowIn.Fields, reflect.ValueOf(rowIn.Value)); err != nil {
        // TODO - переделать на rowIn
        if sqlArgs, err = s.constructSqlInsertArgs(requestID, rowIn.Entity, rowIn.Fields, rowIn.RV); err != nil {
            return err
        }

        { // Обработка в БД
            // При необходимости разобрать SQL
            if err = s.db.PreparexAddSql(sqlFull, true); err != nil {
                return err
            }

            if !externalTx { // работаем в контексте локальной транзакции
                if tx, err = s.db.Beginx(requestID); err != nil {
                    return err
                }
            } else {
                // TODO добавить кеш внешних транзакций
                // tx = getTx
            }

            // Создать строку и считать назад данные
            if err = s.db.QueryRowxStructScan(requestID, tx, sqlFull, rowOut.Value, sqlArgs...); err != nil {
                if !externalTx { // работаем в контексте локальной транзакции
                    _ = s.db.Rollback(requestID, tx)
                }
                return err
            }

            if !externalTx { // работаем в контексте локальной транзакции
                if err = s.db.Commit(requestID, tx); err != nil {
                    return err
                }
            }
        } // Обработка в БД

        _log.Debug("SUCCESS: requestID, entityName, duration", requestID, rowIn.Entity.Name, time.Now().Sub(tic))

        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.db != nil && rowIn != nil && rowOut != nil && rowIn.Value != nil && rowOut.Value != nil {}", []interface{}{s, rowIn, rowOut}).PrintfError()
}
