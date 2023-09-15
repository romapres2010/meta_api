package storagedb

import (
	"context"
	"time"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	_sql "github.com/romapres2010/meta_api/pkg/common/sqlxx"
)

// Execute выполнить код в БД
func (s *Storage) Execute(ctx context.Context, requestID uint64, txId uint64, sqlQuery string, sqlArgs ...interface{}) (err error) {
	if s != nil && s.db != nil {

		_log.Debug("START: requestID", requestID)

		tic := time.Now()
		var tx *_sql.Tx

		//// Обрабатываем только структуры
		//if rowOut.IsSlice {
		//	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if rowOut.IsSlice {}", []interface{}{s, rowOut}).PrintfError()
		//}

		//// Сформировать SQL
		//// TODO - добавить кеширование SQL по списку полей запроса и ответа
		//if sqlFull, err = s.constructSqlInsertReturning(requestID, rowOut.Entity, rowOut.Fields, rowOut.Fields); err != nil {
		//	return err
		//}
		//
		//// Сформировать список аргументов вызова
		//// TODO - переделать на rowOut
		//if sqlArgs, err = s.constructSqlInsertArgs(requestID, rowOut.Entity, rowOut.Fields, rowOut.RV); err != nil {
		//	return err
		//}

		{ // Обработка в БД
			// При необходимости разобрать SQL
			if err = s.db.PreparexAddSql(sqlQuery, true); err != nil {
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
			if _, err := s.db.Exec(requestID, tx, sqlQuery, sqlArgs...); err != nil {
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

		_log.Debug("SUCCESS: requestID, duration", requestID, time.Now().Sub(tic))

		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && s.db != nil {}", []interface{}{s}).PrintfError()
}
