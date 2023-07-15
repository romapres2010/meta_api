package crudservice

import (
    "context"
    "fmt"
    "time"

    _ctx "github.com/romapres2010/meta_api/pkg/common/ctx"
    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
)

// GetEntityMeta извлечь метаданные entity
func (s *Service) GetEntityMeta(ctx context.Context, entityName, format string) (exists bool, outBuf []byte, myerr error) {

    var requestID = _ctx.FromContextHTTPRequestID(ctx) // RequestID передается через context
    var err error
    var tic = time.Now()
    var entity *_meta.Entity

    exists = false

    _log.Debug("START: requestID, entityName", requestID, entityName)

    if s.storage == nil {
        return exists, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "Empty CRUD Service", []interface{}{s.storage}).PrintfError()
    }

    entity = s.GetEntity(entityName)
    if err != nil {
        return exists, nil, err
    }
    if entity == nil {
        return false, nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Does not found Entity Meta with 'entity_name'='%s'", entityName))
    }

    // сформируем ответ
    outBuf, err = s.marshal(requestID, entity, "GetEntityMeta:"+entityName, format)
    if err != nil {
        return false, nil, err
    }

    _log.Debug("SUCCESS: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))

    return true, outBuf, nil
}
