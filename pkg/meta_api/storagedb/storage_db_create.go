package storagedb

import (
	"context"
	"time"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	_meta "github.com/romapres2010/meta_api/pkg/common/meta"
	_sql "github.com/romapres2010/meta_api/pkg/common/sqlxx"
)

// Create создать строку в БД
func (s *Storage) Create(ctx context.Context, requestID uint64, txId uint64, rowIn *_meta.Object, rowOut *_meta.Object) (err error) {
	if s != nil && s.db != nil && rowIn != nil && rowOut != nil && rowIn.Value != nil && rowOut.Value != nil {

		_log.Debug("START: requestID, entityName", requestID, rowIn.Entity.Name)

		tic := time.Now()
		var sqlFull string
		var sqlArgs []interface{}
		var tx *_sql.Tx

		// Обрабатываем только структуры
		if rowIn.IsSlice {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowIn.IsSlice {}", []interface{}{s, rowIn}).PrintfError()
		}

		// Обрабатываем только структуры
		if rowOut.IsSlice {
			return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut.IsSlice {}", []interface{}{s, rowIn}).PrintfError()
		}

		// Сформировать SQL
		// TODO - добавить кеширование SQL по списку полей запроса и ответа
		if sqlFull, err = s.constructSqlInsertReturning(requestID, rowIn.Entity, rowIn.Fields, rowOut.Fields); err != nil {
			return err
		}

		// Сформировать список аргументов вызова
		// TODO - переделать на rowIn
		if sqlArgs, err = s.constructSqlInsertArgs(requestID, rowIn.Entity, rowIn.Fields, rowIn.RV); err != nil {
			return err
		}

		{ // Обработка в БД
			// При необходимости разобрать SQL
			if err = s.db.PreparexAddSql(sqlFull, true); err != nil {
				return err
			}

			if txId == 0 {
				// работаем в контексте локальной транзакции - не помещаем ее в cache
				if tx, err = s.db.BeginTxx(ctx, requestID, nil); err != nil {
					return err
				}
			} else {
				// Транзакция должна существовать в cache
				if tx, err = s.GetTxFromCache(txId); err != nil {
					return err
				}
			}

			// Создать строку и считать назад данные
			if err = s.db.QueryRowxStructScan(requestID, tx, sqlFull, rowOut.Value, sqlArgs...); err != nil {
				if txId == 0 { // работаем в контексте локальной транзакции
					_ = s.db.Rollback(requestID, tx)
				}
				return err
			}

			if txId == 0 { // работаем в контексте локальной транзакции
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
