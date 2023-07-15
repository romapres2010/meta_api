package meta

import (
    "fmt"
    "strings"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
)

type ReferenceType string

const (
    REFERENCE_TYPE_ASSOCIATION ReferenceType = "Association" // Отношение от подчиненной записи на родителя
    REFERENCE_TYPE_COMPOSITION ReferenceType = "Composition" // Отношение от родителя на подчиненные записи
)

// References - ссылки между сущностями
type References []*Reference

// ReferencesMap - ссылки между сущностями
type ReferencesMap map[string]*Reference

// Reference - ссылка между сущностями
type Reference struct {
    Status          string        `yaml:"status" json:"status" xml:"status"`                                           // Статус поля ENABLED, DEPRECATED, ...
    Name            string        `yaml:"name" json:"name" xml:""`                                                     // Имя ключа
    Required        bool          `yaml:"required" json:"required" xml:"required"`                                     // Признак, что ссылка обязательная в сущности
    ToEntityName    string        `yaml:"to_entity" json:"to_entity" xml:"to_entity"`                                  // Имя сущности, на которую ссылаемся
    ToKeyName       string        `yaml:"to_key" json:"to_key" xml:"to_key"`                                           // Имя ключа, на который ссылаемся
    ToReferenceName string        `yaml:"to_reference" json:"to_reference" xml:"to_reference"`                         // Имя reference - зеркального данному Composition-Association
    Type            ReferenceType `yaml:"type" json:"type" xml:"type"`                                                 // Тип ссылки
    FieldsName      []string      `yaml:"fields" json:"fields" xml:"fields"`                                           // Поля сущности, которая ссылается, должны совпадать по списку и типу
    ValidateRule    string        `yaml:"validate_rule" json:"validate_rule" xml:"validate_rule"`                      // Правила валидации поля
    CopyFrom        string        `yaml:"copy_from,omitempty" json:"copy_from,omitempty" xml:"copy_from,omitempty"`    // Скопировать характеристики с другой сущности
    Alias           Alias         `yaml:"alias,omitempty" json:"alias,omitempty" xml:"alias,omitempty"`                // Дополнительные имена, коды и описание
    DbStorage       DbStorage     `yaml:"db_storage,omitempty" json:"db_storage,omitempty" xml:"db_storage,omitempty"` // Параметры хранения в БД
    Tag             Tag           `yaml:"tag,omitempty" json:"tag,omitempty" xml:"tag,omitempty"`                      // Имена различных тегов для парсинга данных

    entity      *Entity    // Сущность, которая ссылается
    toEntity    *Entity    // Сущность, на которую ссылаемся
    toKey       *Key       // Ключ, на который ссылаемся
    toReference *Reference // reference - зеркального данному Composition-Association
    field       *Field     // Виртуальное поле, создаваемое для каждой reference
    fields      Fields     // Поля ключа, после разбора
    fieldsMap   FieldsMap  // Поля ключа, после разбора для быстрого поиска

    fieldsString string // Форматированный список полей ключа для вывода в сообщениях
}

func (ref *Reference) ToEntity() *Entity {
    if ref != nil {
        return ref.toEntity
    }
    return nil
}

func (ref *Reference) ToKey() *Key {
    if ref != nil {
        return ref.toKey
    }
    return nil
}

func (ref *Reference) Field() *Field {
    if ref != nil {
        return ref.field
    }
    return nil
}

func (ref *Reference) ToReference() *Reference {
    if ref != nil {
        return ref.toReference
    }
    return nil
}

func (ref *Reference) FieldsString() string {
    if ref != nil {
        return ref.fieldsString
    }
    return ""
}

func (ref *Reference) Entity() *Entity {
    if ref != nil {
        return ref.entity
    }
    return nil
}

func (ref *Reference) AddFieldsToMap(fieldsMap *FieldsMap) {
    if ref != nil && fieldsMap != nil {
        (*fieldsMap)[ref.field.Name] = ref.field
        for _, field := range ref.fields {
            (*fieldsMap)[field.Name] = field
        }
    }
}

func (ref *Reference) FieldsMap() FieldsMap {
    if ref != nil && ref.fieldsMap != nil {
        return ref.fieldsMap.Copy()
    }
    return nil
}

func (ref *Reference) GetTag(format string, useNameAsDefault bool) string {
    if ref != nil {

        tag := ref.Tag.GetTag(format)
        if tag == "" && useNameAsDefault {
            tag = ref.Name
        }

        return tag
    }
    return ""
}

func (ref *Reference) GetTagName(format string, useNameAsDefault bool) string {
    if ref != nil {

        tag := ref.Tag.GetName(format)
        if tag == "" && useNameAsDefault {
            tag = ref.Name
        }

        return tag
    }
    return ""
}

func (ref *Reference) init(entity *Entity) error {
    if entity != nil {

        ref.entity = entity
        if ref.CopyFrom != "" {
            if err := ref.copyFrom(ref.CopyFrom); err != nil {
                return err
            }
        }

        if ref.Type != REFERENCE_TYPE_ASSOCIATION && ref.Type != REFERENCE_TYPE_COMPOSITION {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s' - incorrect 'type' '%s'", ref.entity.Name, ref.Name, ref.Type))
        }

        if len(ref.FieldsName) == 0 {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s' - empty fields list", ref.entity.Name, ref.Name))
        }

        if ref.Name == "" {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s' - empty 'name'", ref.entity.Name, ref.Name))
        }

        ref.Tag.init()
        ref.fieldsMap = make(FieldsMap, len(ref.FieldsName))
        ref.fields = make(Fields, 0, len(ref.FieldsName))

        for _, fieldName := range ref.FieldsName {
            if field := ref.entity.fieldByNameUnsafe(fieldName); field != nil {

                if field.Status != STATUS_ENABLED {
                    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s' - field '%s' must be enabled", ref.entity.Name, ref.Name, fieldName))
                }

                if ref.Required && !field.Required {
                    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s' is reqired - field '%s' must be also reqired", ref.entity.Name, ref.Name, fieldName))
                }

                if _, ok := ref.fieldsMap[field.Name]; ok {
                    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s'  Reference '%s'  - duplicate field '%s'", ref.entity.Name, ref.Name, fieldName))
                } else {
                    ref.fieldsMap[field.Name] = field
                    field.references = append(field.references, ref) // поле содержит список reference, в состав которых оно входит
                }

                ref.fields = append(ref.fields, field)
                ref.fieldsString = ref.fieldsString + ", " + fieldName + "(" + field.InternalType + ")"

            } else {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s' - field '%s' not found", ref.entity.Name, ref.Name, fieldName))
            }
            ref.fieldsString = strings.TrimLeft(ref.fieldsString, ", ")
        }

        { // Проверим наличие связанной сущности правильность типов полей

            if ref.entity.meta == nil {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s'['%s'] - empty meta pointer", ref.entity.Name, ref.Name, ref.fieldsString))
            }

            if ref.ToEntityName == "" {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s'['%s'] - empty 'to_entity_name'", ref.entity.Name, ref.Name, ref.fieldsString))
            }

            if ref.toEntity = ref.entity.meta.GetEntityUnsafe(ref.ToEntityName); ref.toEntity == nil {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s'['%s'] - reference Entity '%s' does not exist", ref.entity.Name, ref.Name, ref.fieldsString, ref.ToEntityName))
            }

            if ref.toKey = ref.toEntity.KeyByName(ref.ToKeyName); ref.toKey == nil {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s'['%s'] - reference Entity '%s' Key '%s' does not exist", ref.entity.Name, ref.Name, ref.fieldsString, ref.ToEntityName, ref.ToKeyName))
            }

            if len(ref.fields) != len(ref.toKey.fields) {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s'['%s'] - reference Entity '%s' Key '%s'['%s'] has non equal field quantity", ref.entity.Name, ref.Name, ref.fieldsString, ref.ToEntityName, ref.ToKeyName, ref.toKey.fieldsString))
            }

            // сравним типы полей
            for i, _ := range ref.fields {
                if !ref.fields[i].reflectType.AssignableTo(ref.toKey.fields[i].reflectType) {
                    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s'['%s'] - reference Entity '%s' Key '%s'['%s'] has non equal field type in position '%d'", ref.entity.Name, ref.Name, ref.fieldsString, ref.ToEntityName, ref.ToKeyName, ref.toKey.fieldsString, i))
                }
            }

            // Найти связанный reference
            if ref.ToReferenceName != "" {
                if ref.toReference = ref.toEntity.ReferenceByName(ref.ToReferenceName); ref.toReference == nil {
                    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s'['%s'] - reference Entity '%s' ToReference '%s' does not exist", ref.entity.Name, ref.Name, ref.fieldsString, ref.ToEntityName, ref.ToReferenceName))
                }

                if ref.toReference.Status != STATUS_ENABLED {
                    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s'['%s'] - reference Entity '%s' ToReference '%s' has not incorrect status='%s'", ref.entity.Name, ref.Name, ref.fieldsString, ref.ToEntityName, ref.ToReferenceName, ref.toReference.Status))
                }
            }

            // Добавим в список для обратной связи сущностей
            ref.toEntity.addReferenceBy(ref)

        } // Проверим наличие связанной сущности правильность типов полей

        return nil
    }
    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Reference '%s' - empty Entity", ref.Name))
}

func (ref *Reference) copyFrom(fromRefName string) (err error) {
    if ref.entity != nil {

        if fromRefName != "" {
            fromReferenceNameSplit := strings.Split(fromRefName, ".")

            // Формат должен быть 'EntityName'.'ReferenceName',
            if len(fromReferenceNameSplit) != 2 {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s' - 'copy_from'=['%s'] must be 'EntityName.ReferenceName'", ref.entity.Name, ref.Name, fromRefName))
            }

            // Найти сущность
            fromEntity := ref.entity.meta.GetEntityUnsafe(fromReferenceNameSplit[0])
            if fromEntity == nil {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s' - 'copy_from'='%s' 'EntityName'='%s' was not found", ref.entity.Name, ref.Name, fromRefName, fromReferenceNameSplit[0]))
            }

            // Найти reference
            fromRef := fromEntity.ReferenceByName(fromReferenceNameSplit[1])
            if fromRef == nil {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s' - 'copy_from'='%s' 'ReferenceName'='%s' was not found", ref.entity.Name, ref.Name, fromRefName, fromReferenceNameSplit[1]))
            }

            if fromRef.Status != STATUS_ENABLED {
                return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Reference '%s' - 'copy_from'='%s' 'ReferenceName'='%s' has not incorrect status='%s'", ref.entity.Name, ref.Name, fromRefName, fromReferenceNameSplit[1], fromRef.Status))
            }

            if ref.Type == "" {
                ref.Type = fromRef.Type
            }

            if len(ref.FieldsName) == 0 {
                ref.FieldsName = fromRef.FieldsName
            }

            if ref.ValidateRule == "" {
                ref.ValidateRule = fromRef.ValidateRule
            }

            ref.Alias.copyFrom(fromRef.Alias, false)

            ref.DbStorage.copyFrom(fromRef.DbStorage, false)

            ref.Tag.copyFrom(fromRef.Tag, false)
        }

        return nil
    }
    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Reference '%s' - empty Entity", ref.Name))
}
