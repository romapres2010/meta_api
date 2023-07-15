package meta

import (
	"encoding"
	"fmt"
	"reflect"
	"strings"
	"sync"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
)

const STATUS_ENABLED = "ENABLED"
const STATUS_DEPRECATED = "DEPRECATED"

// Alias - дополнительные имена и описание
type Alias struct {
    DisplayName  string `yaml:"display_name,omitempty" json:"display_name,omitempty" xml:"display_name,omitempty"`    // Имя для отображения
    FullName     string `yaml:"full_name,omitempty" json:"full_name,omitempty" xml:"full_name,omitempty"`             // Полное имя для вывода в логи и ошибки
    Description  string `yaml:"description,omitempty" json:"description,omitempty" xml:"description,omitempty"`       // Дополнительное описание
    ExternalName string `yaml:"external_name,omitempty" json:"external_name,omitempty" xml:"external_name,omitempty"` // Имя во внешней системе
}

func (alias *Alias) copyFrom(aliasFrom Alias, overwrite bool) {
    if alias.DisplayName == "" || overwrite {
        alias.DisplayName = aliasFrom.DisplayName
    }

    if alias.FullName == "" || overwrite {
        alias.FullName = aliasFrom.FullName
    }

    if alias.Description == "" || overwrite {
        alias.Description = aliasFrom.Description
    }

    if alias.ExternalName == "" || overwrite {
        alias.ExternalName = aliasFrom.ExternalName
    }
}

// DbStorage - параметры для хранения в БД
type DbStorage struct {
    StorageName     string `yaml:"storage_name,omitempty" json:"storage_name,omitempty" xml:"storage_name,omitempty"`                // Имя хранилища для сущности
    SchemaName      string `yaml:"schema_name,omitempty" json:"schema_name,omitempty" xml:"schema_name,omitempty"`                   // Имя схемы таблицы для хранения сущности
    TableName       string `yaml:"table_name,omitempty" json:"table_name,omitempty" xml:"table_name,omitempty"`                      // Имя таблицы для хранения сущности
    ObjectName      string `yaml:"object_name,omitempty" json:"object_name,omitempty" xml:"object_name,omitempty"`                   // Имя объекта БД
    ColumnName      string `yaml:"column_name,omitempty" json:"column_name,omitempty" xml:"column_name,omitempty"`                   // Имя поля в таблице для хранения
    ColumnType      string `yaml:"column_type,omitempty" json:"column_type,omitempty" xml:"column_type,omitempty"`                   // Тип поля в таблице для хранения
    ColumnDefault   string `yaml:"column_default,omitempty" json:"column_default,omitempty" xml:"column_default,omitempty"`          // Значение по умолчанию поля в таблице для хранения
    ColumnMandatory bool   `yaml:"column_mandatory,omitempty" json:"column_mandatory,omitempty" xml:"column_mandatory,omitempty"`    // Обязательность поля в таблице для хранения
    DirectSqlSelect string `yaml:"direct_sql_select,omitempty" json:"direct_sql_select,omitempty" xml:"direct_sql_select,omitempty"` // Прямой SQL для доступа к данным таблицы
    DirectSqlWhere  string `yaml:"direct_sql_where,omitempty" json:"direct_sql_where,omitempty" xml:"direct_sql_where,omitempty"`    // Дополнительное правило Where, добавляемое через AND
}

func (storage *DbStorage) copyFrom(storageFrom DbStorage, overwrite bool) {
    if storage.StorageName == "" || overwrite {
        storage.StorageName = storageFrom.StorageName
    }

    if storage.SchemaName == "" || overwrite {
        storage.SchemaName = storageFrom.SchemaName
    }

    if storage.TableName == "" || overwrite {
        storage.TableName = storageFrom.TableName
    }

    if storage.ObjectName == "" || overwrite {
        storage.ObjectName = storageFrom.ObjectName
    }

    if storage.ColumnName == "" || overwrite {
        storage.ColumnName = storageFrom.ColumnName
    }

    if storage.ColumnType == "" || overwrite {
        storage.ColumnType = storageFrom.ColumnType
    }

    if storage.ColumnDefault == "" || overwrite {
        storage.ColumnDefault = storageFrom.ColumnDefault
    }

    if storage.ColumnMandatory != true || overwrite {
        storage.ColumnMandatory = storageFrom.ColumnMandatory
    }

    if storage.DirectSqlSelect == "" || overwrite {
        storage.DirectSqlSelect = storageFrom.DirectSqlSelect
    }

    if storage.DirectSqlWhere == "" || overwrite {
        storage.DirectSqlWhere = storageFrom.DirectSqlWhere
    }
}

// Modify - параметры управления модификацией объекта
type Modify struct {
    CreateRestrict   bool `yaml:"create_restrict,omitempty" json:"create_restrict,omitempty" xml:"create_restrict,omitempty"`       // Признак, что запрещено вставлять данные в сущность или поле
    RetrieveRestrict bool `yaml:"retrieve_restrict,omitempty" json:"retrieve_restrict,omitempty" xml:"retrieve_restrict,omitempty"` // Признак, что запрещено считывать данные в сущность или поле
    UpdateRestrict   bool `yaml:"update_restrict,omitempty" json:"update_restrict,omitempty" xml:"update_restrict,omitempty"`       // Признак, что запрещено обновлять данные в сущность или поле
    DeleteRestrict   bool `yaml:"delete_restrict,omitempty" json:"delete_restrict,omitempty" xml:"delete_restrict,omitempty"`       // Признак, что запрещено удалять данные в сущность или поле
    CopyRestrict     bool `yaml:"copy_restrict,omitempty" json:"copy_restrict,omitempty" xml:"copy_restrict,omitempty"`             // Признак, что запрещено копировать сущность или поле при внутренней обработке
    VisibleRestrict  bool `yaml:"visible_restrict,omitempty" json:"visible_restrict,omitempty" xml:"visible_restrict,omitempty"`    // Признак, что запрещено показывать полей
}

type Meta struct {
    Status string `yaml:"status,omitempty" json:"status,omitempty" xml:"status,omitempty"` // Статус поля ENABLED, DEPRECATED, ...
    Name   string `yaml:"name,omitempty" json:"name,omitempty" xml:"name,omitempty"`       // Имя меты

    Entities  Entities  `yaml:"entities,omitempty" json:"entities,omitempty" xml:"entities,omitempty"` // Сущности в "правильном" порядке для создания
    entityMap EntityMap // Сущности для быстрого поиска

    mx sync.RWMutex
}

func NewMeta() *Meta {
    meta := &Meta{
        entityMap: NewEntityMap(),
    }
    return meta
}

func (meta *Meta) Lock() {
    if meta != nil {
        meta.mx.Lock()
    }
}

func (meta *Meta) Unlock() {
    if meta != nil {
        meta.mx.Unlock()
    }
}

func (meta *Meta) RLock() {
    if meta != nil {
        meta.mx.RLock()
    }
}

func (meta *Meta) RUnlock() {
    if meta != nil {
        meta.mx.RUnlock()
    }
}

func (meta *Meta) initUnsafe() error {

    // Сохраним предыдущее состояние, если ошибка, то восстановим его
    prevEntityMap := meta.entityMap

    // Наполняем entityMap
    meta.entityMap = NewEntityMap()
    for _, entity := range meta.Entities {
        meta.entityMap.Set(entity.Name, entity)
    }

    // Инициация сущностей, кроме reference
    for _, entity := range meta.Entities {
        if err := entity.init(meta); err != nil {
            meta.entityMap = prevEntityMap // восстановим предыдущее состояние
            return err
        }
    }

    // Инициация reference
    for _, entity := range meta.Entities {
        if err := entity.initReferences(); err != nil {
            meta.entityMap = prevEntityMap // восстановим предыдущее состояние
            return err
        }
    }

    return nil
}

func (meta *Meta) Init() error {
    if meta != nil {
        meta.mx.Lock()
        defer meta.mx.Unlock()

        return meta.initUnsafe()
    }
    return nil
}

func (meta *Meta) SetUnsafe(entity *Entity, doReplace bool, doInit bool) error {
    if meta != nil && entity != nil {

        if entity.Name == "" {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Meta '%s' - empty Entity name", meta.Name))
        }

        _log.Info("START: entityName, doReplace, doInit", entity.Name, doReplace, doInit)

        // Сохраним полную копию
        prevEntities := make(Entities, len(meta.Entities))
        copy(prevEntities, meta.Entities)

        var replacedIdx = -1

        for i, _ := range meta.Entities {
            if meta.Entities[i].Name == entity.Name {
                if doReplace {
                    replacedIdx = i
                    meta.Entities[i] = entity
                    break
                } else {
                    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Meta '%s' Entity '%s' - already exists", meta.Name, entity.Name))
                }
            }
        }

        // Сущности не существует
        if replacedIdx == -1 {
            meta.Entities = append(meta.Entities, entity)
        }

        if doInit {
            err := meta.initUnsafe() // Блокировка уже выставлена
            if err != nil {
                // Восстановим копию
                meta.Entities = make(Entities, len(prevEntities))
                copy(meta.Entities, prevEntities)
                return err
            }
        }

        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if meta != nil && entity != nil {}", []interface{}{meta, entity}).PrintfError()
}

func (meta *Meta) Set(entity *Entity, doReplace bool, doInit bool) error {
    if meta != nil && entity != nil {

        _log.Info("START: entityName, doReplace, doInit", entity.Name, doReplace, doInit)
        meta.mx.Lock()
        defer meta.mx.Unlock()
        _log.Info("START - after lock: entityName, doReplace, doInit", entity.Name, doReplace, doInit)

        return meta.SetUnsafe(entity, doReplace, doInit)
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if meta != nil && entity != nil {}", []interface{}{meta, entity}).PrintfError()
}

func (meta *Meta) GetEntitySafe(entityName string) *Entity {
    if meta != nil {
        return meta.entityMap.GetEntitySafe(entityName)
    }
    return nil
}

func (meta *Meta) GetEntity(entityName string) *Entity {
    if meta != nil {
        meta.mx.RLock()
        defer meta.mx.RUnlock()

        return meta.entityMap.GetEntity(entityName)
    }
    return nil
}

func (meta *Meta) GetEntityUnsafe(entityName string) *Entity {
    if meta != nil {
        return meta.entityMap.GetEntity(entityName)
    }
    return nil
}

func (meta *Meta) GetDisplayName(entityName string) string {
    if meta != nil {
        return meta.entityMap.GetDisplayName(entityName)
    }
    return ""
}

func (meta *Meta) GetFullName(entityName string) string {
    if meta != nil {
        return meta.entityMap.GetFullName(entityName)
    }
    return ""
}

func (meta *Meta) GetFieldDisplayName(entityName string, fieldName string) string {
    if meta != nil {
        return meta.entityMap.GetFieldDisplayName(entityName, fieldName)
    }
    return ""
}

func (meta *Meta) GetFieldFullName(entityName string, fieldName string) string {
    if meta != nil {
        return meta.entityMap.GetFieldFullName(entityName, fieldName)
    }
    return ""
}

func ArgToString(arg interface{}) string {
    if arg == nil {
        return ""
    } else {

        // Интерфейс может не содержать данные, если это указатель
        //val := reflect.Indirect(reflect.ValueOf(arg))
        val := reflect.ValueOf(arg)
        if !(val.IsValid() && !val.IsZero()) {
            return ""
        }

        switch f := arg.(type) {
        case string:
            return f
        case *string:
            return *f
        default:
            if argTM, ok := f.(encoding.TextMarshaler); ok {
                if argTM != nil {
                    text, err := argTM.MarshalText()
                    if err != nil {
                        return fmt.Sprintf("%v", arg) // ключевое поле может быть любого типа - приводим к строке
                    } else {
                        return string(text)
                    }
                } else {
                    return ""
                }
            } else {
                return fmt.Sprintf("%v", arg) // ключевое поле может быть любого типа - приводим к строке
            }
        }
    }
}

// ArgsAllEmpty - все аргументы пустые
func ArgsAllEmpty(args []interface{}) bool {
    if len(args) == 0 {
        return true
    }

    anyNotEmpty := false
    for _, arg := range args {
        val := reflect.ValueOf(arg)
        if val.IsValid() && !val.IsZero() {
            anyNotEmpty = true
            break
        }
    }
    return anyNotEmpty == false
}

func ArgsToStrings(args ...interface{}) []string {

    argsStr := make([]string, 0, len(args))

    // Преобразовать к строке
    for _, arg := range args {
        argsStr = append(argsStr, ArgToString(arg))
    }
    return argsStr
}

func ArgsToString(sep string, args ...interface{}) string {
    if len(args) == 0 {
        return ""
    } else {
        return strings.Join(ArgsToStrings(args...), sep)
    }
}

func ArgsSliceToStrings(args []interface{}) []string {

    argsStr := make([]string, 0, len(args))

    // Преобразовать к строке
    for _, arg := range args {
        argsStr = append(argsStr, ArgToString(arg))
    }
    return argsStr
}

func ArgsSliceToString(sep string, args []interface{}) string {
    if len(args) == 0 {
        return ""
    } else {
        return strings.Join(ArgsToStrings(args), sep)
    }
}

func ArgsMapToStrings(sep string, args map[string]interface{}) string {

    if len(args) == 0 {
        return ""
    }

    argsStr := make([]string, 0, len(args))

    for _, arg := range args {
        argsStr = append(argsStr, ArgToString(arg))
    }
    return strings.Join(argsStr, sep)
}
