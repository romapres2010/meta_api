package meta

import (
	"fmt"
	"time"

	"encoding/json"
	"encoding/xml"
	"gopkg.in/yaml.v3"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	_metrics "github.com/romapres2010/meta_api/pkg/common/metrics"
)

// reSetFromDefinition - сформировать определение новой сущности через ее определение
func (entity *Entity) reSetFromDefinition() (err error) {
	if entity != nil {

		definition := entity.Definition

		return entity.setFromDefinition(&definition)

	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil {}", []interface{}{entity}).PrintfError()
}

// setFromDefinition - сформировать определение новой сущности через новое определение
func (entity *Entity) setFromDefinition(definition *Definition) (err error) {
	if entity != nil && definition != nil {

		// Только новые сущности
		if entity.isInit {
			return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - already init can not be set from definition", entity.Name))
		}

		// проверка корректности
		if err = definition.check(); err != nil {
			return err
		}

		// Полная очистка сущности
		entity.clear()

		if err = unmarshal(definition.Buf, entity, "setFromDefinition: "+definition.Name, definition.Format); err != nil {
			return err
		}

		// сохраним определение как копию
		entity.Definition = *definition

		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && definition != nil {}", []interface{}{entity, definition}).PrintfError()
}

// unmarshal разобрать произвольную структуру из 'json', 'yaml', 'xml'
func unmarshal(buf []byte, val any, name string, format string) (err error) {
	_log.Debug("START: name", name)

	tic := time.Now()

	switch format {
	case "json":
		if err = json.Unmarshal(buf, val); err != nil {
			return _err.WithCauseTyped(_err.ERR_JSON_UNMARSHAL_ERROR, _err.ERR_UNDEFINED_ID, err).PrintfError()
		}
	case "xml":
		if err = xml.Unmarshal(buf, val); err != nil {
			return _err.WithCauseTyped(_err.ERR_XML_UNMARSHAL_ERROR, _err.ERR_UNDEFINED_ID, err).PrintfError()
		}
	case "yaml":
		if err = yaml.Unmarshal(buf, val); err != nil {
			return _err.WithCauseTyped(_err.ERR_YAML_UNMARSHAL_ERROR, _err.ERR_UNDEFINED_ID, err).PrintfError()
		}
	default:
		return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "Allowed only 'format'='json', 'yaml', 'xml'", format).PrintfError()
	}
	_metrics.IncUnMarshalingDurationVec(format+": "+name, time.Now().Sub(tic))

	_log.Debug("SUCCESS: name, duration", name, time.Now().Sub(tic))
	return nil
}
