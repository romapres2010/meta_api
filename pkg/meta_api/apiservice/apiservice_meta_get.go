package apiservice

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/src-d/proteus.v1/protobuf"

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

	if s.storageMap == nil {
		return exists, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "Empty API Service", []interface{}{s.storageMap}).PrintfError()
	}

	entity = s.GetEntity(entityName)
	if err != nil {
		return exists, nil, err
	}
	if entity == nil {
		return false, nil, _err.NewTyped(_err.ERR_ERROR, requestID, fmt.Sprintf("Does not found Entity Meta with 'entity_name'='%s'", entityName))
	}

	if format == "proto" {
		tmpPath, err := os.MkdirTemp("", "entity_meta")
		if err != nil {
			return false, nil, err
		}

		msg := &protobuf.Message{}
		{
			msg.Docs = []string{strings.Join([]string{entity.Alias.FullName, entity.Alias.Description}, " ")}
			msg.Name = entity.Name

			for i, field := range entity.Fields {
				if !field.System && field.Reference() == nil {
					f := &protobuf.Field{
						Docs:     []string{strings.Join([]string{field.Alias.FullName, field.Alias.Description}, " ")},
						Name:     field.Name,
						Pos:      i,
						Repeated: false,
						Type:     protobuf.NewBasic("string"),
						Options:  nil,
					}
					msg.Fields = append(msg.Fields, f)
				}
			}

		}

		pkg := &protobuf.Package{
			Name:     "meta" + entity.Name,
			Imports:  []string{"google/protobuf/timestamp.proto"},
			Messages: []*protobuf.Message{msg},
			//Enums:    []*protobuf.Enum{mockEnum},
			//Options:  protobuf.Options{"foo": protobuf.NewLiteralValue("true")},
			//RPCs:     mockRpcs,
		}

		generator := protobuf.NewGenerator(tmpPath)
		err = generator.Generate(pkg)
		if err != nil {
			return false, nil, err
		}

		outBuf, err = os.ReadFile(filepath.Join(tmpPath, "generated.proto"))
		if err != nil {
			return false, nil, err
		}

	} else {
		// сформируем ответ
		outBuf, err = s.marshal(requestID, entity, "GetEntityMeta", entityName, format)
		if err != nil {
			return false, nil, err
		}
	}

	_log.Debug("SUCCESS: requestID, entityName, duration", requestID, entityName, time.Now().Sub(tic))

	return true, outBuf, nil
}
