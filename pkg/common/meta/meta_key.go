package meta

import (
    "fmt"
    "strings"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
)

type KeyType string

const (
    KEY_TYPE_PK KeyType = "PK"
    KEY_TYPE_UK KeyType = "UK"
    KEY_TYPE_FK KeyType = "FK"
)

// Keys - ключи сущности
type Keys []*Key

// KeysMap - ключи сущности
type KeysMap map[string]*Key

// Key - ключ сущности
type Key struct {
    Status     string   `yaml:"status" json:"status" xml:"status"`                                        // Статус поля ENABLED, DEPRECATED, ...
    Name       string   `yaml:"name" json:"name" xml:"name"`                                              // Имя ключа
    Type       KeyType  `yaml:"type" json:"type" xml:"type"`                                              // Тип ключа
    FieldsName []string `yaml:"fields" json:"fields" xml:"fields"`                                        // Поля ключа
    CopyFrom   string   `yaml:"copy_from,omitempty" json:"copy_from,omitempty" xml:"copy_from,omitempty"` // Скопировать характеристики с другой сущности

    Alias     Alias     `yaml:"alias,omitempty" json:"alias,omitempty" xml:"alias,omitempty"`                // Дополнительные имена, коды и описание
    DbStorage DbStorage `yaml:"db_storage,omitempty" json:"db_storage,omitempty" xml:"db_storage,omitempty"` // Параметры хранения в БД
    Modify    Modify    `yaml:"modify,omitempty" json:"modify,omitempty" xml:"modify,omitempty"`             // Разрешенные операции с полями ключа

    entity       *Entity   // Сущность к которой относится ключ
    fields       Fields    // Поля ключа, после разбора
    fieldsMap    FieldsMap // Поля ключа, после разбора для быстрого поиска
    fieldsString string    // Сформатированный список полей ключа
}

func (key *Key) Entity() *Entity {
    if key != nil {
        return key.entity
    }
    return nil
}

func (key *Key) Fields() Fields {
    if key != nil {
        return key.fields
    }
    return nil
}

func (key *Key) FieldsString() string {
    if key != nil {
        return key.fieldsString
    }
    return ""
}

func (key *Key) AddFieldsToMap(fieldsMap *FieldsMap) {
    if key != nil && fieldsMap != nil {
        for _, field := range key.fields {
            (*fieldsMap)[field.Name] = field
        }
    }
}

func (key *Key) FieldsMap() FieldsMap {
    if key != nil && key.fieldsMap != nil {
        return key.fieldsMap.Copy()
    }
    return nil
}

func (key *Key) init(entity *Entity) error {
    if entity != nil {

        key.entity = entity

        if key.CopyFrom != "" {
            if err := key.copyFrom(key.CopyFrom); err != nil {
                return err
            }
        }

        if key.Type != KEY_TYPE_PK && key.Type != KEY_TYPE_UK && key.Type != KEY_TYPE_FK {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Key '%s' - incorrect type '%s'", key.entity.Name, key.Name, key.Type))
        }

        if len(key.FieldsName) == 0 {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Key '%s' - empty fields list", key.entity.Name, key.Name))
        }

        if key.Name == "" {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Key '%s' - empty 'name'", key.entity.Name, key.Name))
        }

        key.fieldsMap = make(FieldsMap, len(key.FieldsName))
        key.fields = make(Fields, 0, len(key.FieldsName))

        for _, fieldName := range key.FieldsName {
            if field := key.entity.fieldByNameUnsafe(fieldName); field != nil {

                if field.Status != STATUS_ENABLED {
                    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Key '%s' - field '%s' must be enabled", key.entity.Name, key.Name, fieldName))
                }

                if _, ok := key.fieldsMap[field.Name]; ok {
                    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s'  Key '%s'  - duplicate field '%s'", key.entity.Name, key.Name, fieldName))
                } else {
                    key.fieldsMap[field.Name] = field
                }

                key.fields = append(key.fields, field)
                key.fieldsString = key.fieldsString + ", " + fieldName + "(" + field.InternalType + ")"

            } else {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Key '%s' - field '%s' not found", key.entity.Name, key.Name, fieldName))
            }
            key.fieldsString = strings.TrimLeft(key.fieldsString, ", ")
        }
        return nil
    }
    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Key '%s' - empty Entity", key.Name))
}

func (key *Key) copyFrom(fromKeyName string) (err error) {
    if key.entity != nil {

        if fromKeyName != "" {
            fromFieldNameSplit := strings.Split(fromKeyName, ".")

            // Формат должен быть 'EntityName'.'KeyName',
            if len(fromFieldNameSplit) != 2 {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Key '%s' - 'copy_from'=['%s'] must be 'EntityName.KeyName'", key.entity.Name, key.Name, fromKeyName))
            }

            // Найти сущность
            fromEntity := key.entity.meta.GetEntityUnsafe(fromFieldNameSplit[0])
            if fromEntity == nil {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Key '%s' - 'copy_from'='%s' 'EntityName'='%s' was not found", key.entity.Name, key.Name, fromKeyName, fromFieldNameSplit[0]))
            }

            // Найти ключ
            fromField := fromEntity.KeyByName(fromFieldNameSplit[1])
            if fromField == nil {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Key '%s' - 'copy_from'='%s' 'KeyName'='%s' was not found", key.entity.Name, key.Name, fromKeyName, fromFieldNameSplit[1]))
            }

            if fromField.Status != STATUS_ENABLED {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Key '%s' - 'copy_from'='%s' 'KeyName'='%s' has not incorrect status='%s'", key.entity.Name, key.Name, fromKeyName, fromFieldNameSplit[1], fromField.Status))
            }

            if key.Type == "" {
                key.Type = fromField.Type
            }

            if len(key.FieldsName) == 0 {
                key.FieldsName = fromField.FieldsName
            }

            key.Alias.copyFrom(fromField.Alias, false)

            key.DbStorage.copyFrom(fromField.DbStorage, false)

        }

        return nil
    }
    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Key '%s' - empty Entity", key.Name))
}
