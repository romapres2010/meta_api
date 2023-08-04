package apiservice

import (
	"context"
	"reflect"
	"time"

	"mime/multipart"

	_ctx "github.com/romapres2010/meta_api/pkg/common/ctx"
	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	storage "github.com/romapres2010/meta_api/pkg/meta_api/storageservice"
)

// XlsMarshal извлечь данные и преобразовать в XLS
func (s *Service) XlsMarshal(ctx context.Context, entityName string, queryOptions storage.QueryOptions, inFile multipart.File) (outBuf []byte, err error) {
	if s != nil && s.storageMap != nil && entityName != "" {

		var requestID = _ctx.FromContextHTTPRequestID(ctx) // RequestID передается через context
		var tic = time.Now()
		var queryOptionsParse *QueryOptionsParse
		var processOptions *ProcessOptions
		var rowsOutPtr interface{}
		keepRLock := false

		_log.Debug("START: requestID, entityName", requestID, entityName)

		if queryOptionsParse, processOptions, err = s.parseQueryOptions(ctx, requestID, entityName, "xls", queryOptions); err != nil {
			return nil, err
		}

		if _, rowsOutPtr, err = s.selectUnsafe(ctx, requestID, queryOptionsParse.TxExternalId, queryOptionsParse.Entity, processOptions, queryOptionsParse.Fields, queryOptions, queryOptionsParse.UseCache, queryOptionsParse.EmbedError, queryOptionsParse.Validate, queryOptionsParse.OutTrace, keepRLock, queryOptionsParse.CascadeUp, queryOptionsParse.CascadeDown, nil); err != nil {
			return nil, err
		}

		// сформируем ответ
		outBuf, err = s.MarshalXls(requestID, reflect.Indirect(reflect.ValueOf(rowsOutPtr)).Interface(), "Select:"+entityName, inFile)
		if err != nil {
			return nil, err
		}

		_log.Debug("SUCCESS: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))
		return outBuf, nil
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if s != nil && s.storageMap != nil && entityName != '' {}", []interface{}{s, entityName}).PrintfError()
}
