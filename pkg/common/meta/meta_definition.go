package meta

import (
    "fmt"

    "encoding/json"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
)

// Definition - определение сущности
type Definition struct {
    Name           string           `yaml:"name,omitempty" json:"name,omitempty" xml:"name,omitempty"`                      // Имя сущности
    Source         string           `yaml:"source,omitempty" json:"source,omitempty" xml:"source,omitempty"`                // Источник определения сущности REST, File, DB
    Format         string           `yaml:"format,omitempty" json:"format,omitempty" xml:"format,omitempty"`                // Тип определения JSON, YAML, XML
    Json           *json.RawMessage `yaml:"text,omitempty" json:"text,omitempty" xml:"text,omitempty"`                      // Текст определения в читаемом формате
    SourceFileName string           `yaml:"source_file,omitempty" json:"source_file,omitempty" xml:"source_file,omitempty"` // Внешний файл с определением

    Buf []byte `yaml:"-" json:"-" xml:"-"` // Текст определения
}

func (definition *Definition) check() error {
    if definition != nil {
        if definition.Name == "" {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' definition - empty entity name", definition.Name)).PrintfError()
        }

        if !(definition.Format == "json" || definition.Format == "yaml" || definition.Format == "xml") {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' definition - allowed only 'format'='json', 'yaml', 'xml' '%s'", definition.Name, definition.Format)).PrintfError()
        }

        if !(definition.Source == "REST" || definition.Source == "File" || definition.Source == "DB") {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' definition - allowed only 'source'='REST', 'File', 'DB' '%s'", definition.Name, definition.Source)).PrintfError()
        }

        if len(definition.Buf) == 0 {
            return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' definition - empty definition buffer", definition.Name)).PrintfError()
        }

        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if definition != nil {}", []interface{}{definition}).PrintfError()
}

func (meta *Meta) newFromDefinition(definition *Definition) (*Entity, error) {
    if meta != nil && definition != nil {

        entity := meta.newEntity(definition.Name)

        if err := entity.setFromDefinition(definition); err != nil {
            return nil, err
        }

        return entity, nil
    }

    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if meta != nil && definition != nil {}", []interface{}{meta, definition}).PrintfError()
}

// reSetFromDefinition - сформировать определение новой сущности через ее определение
func (entity *Entity) resetFromDefinition() (err error) {
    if entity != nil {

        definition := entity.Definition

        // Полная очистка сущности
        entity.clear()

        return entity.setFromDefinition(definition)

    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil {}", []interface{}{entity}).PrintfError()
}

// setFromDefinition - сформировать определение новой сущности через новое определение
func (entity *Entity) setFromDefinition(definition *Definition) (err error) {
    if entity != nil && definition != nil {

        // Только новые сущности
        if entity.isInit {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - already init - can not be set from definition", entity.Name))
        }

        // проверка корректности
        if err = definition.check(); err != nil {
            return err
        }

        if err = unmarshal(definition.Buf, entity, "setFromDefinition: "+definition.Name, definition.Format); err != nil {
            return err
        }

        // сохраним определение как копию
        definitionCopy := *definition
        entity.Definition = &definitionCopy

        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && definition != nil {}", []interface{}{entity, definition}).PrintfError()
}
