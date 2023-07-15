package meta

import (
    "fmt"
    "reflect"
    "strings"
    "sync"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _recover "github.com/romapres2010/meta_api/pkg/common/recover"
)

const TYPE_CACHE_KEY_PREFIX_ALL = "ALL"
const TYPE_CACHE_KEY_PREFIX_EMPTY_TAG = "EMPTY_TAG"

func (entity *Entity) StructOf(restrictFields FieldsMap, validate, processJson, processDb, processXml, processYaml, processXls bool, addXmlName bool) (structType reflect.Type, err error) {
    if entity != nil {

        var cnt int
        var errDetail []string
        var structFields []reflect.StructField
        var isRestrictFields = restrictFields != nil && len(restrictFields) > 0

        // Функция восстановления после паники в reflect
        defer func() {
            if r := recover(); r != nil {
                err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "StructOf", entity.Name, structFields)
            }
        }()

        if isRestrictFields {
            structFields = make([]reflect.StructField, 0, len(restrictFields))
        } else {
            structFields = make([]reflect.StructField, 0, len(entity.StructFields))
        }

        // Создадим структуру для разбора
        for _, field := range entity.StructFields {

            // Ограничить поля определенным списком
            if isRestrictFields {
                if _, ok := restrictFields[field.Name]; !ok {
                    continue
                }
            }

            if field.reflectType == nil {
                return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' - empty reflectType", field.entity.Name, field.Name))
            }

            cnt++ // порядковый номер поля при добавлении структуру

            structTag := ""
            { // structTag
                if processJson {
                    if field.Tag.Json != "" {
                        structTag = structTag + ` json:"` + field.Tag.Json + `"`
                    }
                } else {
                    structTag = structTag + ` json:"-"` // принудительно выключаем tag
                }

                if validate {
                    if field.ValidateRule != "" {
                        structTag = structTag + ` validate:"` + field.ValidateRule + `"`
                    }
                }

                if processDb {
                    if field.Tag.Db != "" {
                        structTag = structTag + ` db:"` + field.Tag.Db + `"`
                        if field.Tag.Sql != "" {
                            structTag = structTag + ` sql:"` + field.Tag.Sql + `"`
                        }
                    }
                } else {
                    structTag = structTag + ` db:"-"` // принудительно выключаем tag
                }

                if processXml {
                    if field.Tag.Xml != "" {
                        structTag = structTag + ` xml:"` + field.Tag.Xml + `"`
                        //
                        //if field.Name == "XMLName" {
                        //    if addXmlName { // Если запрещено добавлять tag для XMLName
                        //        structTag = structTag + ` xml:"` + field.Tag.Xml + `"`
                        //    }
                        //} else {
                        //    structTag = structTag + ` xml:"` + field.Tag.Xml + `"`
                        //}
                    }
                } else {
                    structTag = structTag + ` xml:"-"` // принудительно выключаем tag
                }

                if processYaml {
                    if field.Tag.Yaml != "" {
                        structTag = structTag + ` yaml:"` + field.Tag.Yaml + `"`
                    }
                } else {
                    structTag = structTag + ` yaml:"-"` // принудительно выключаем tag
                }

                if processXls {
                    if field.Tag.Xls != "" && field.Tag.Xls != "-" {
                        structTag = structTag + ` title:"` + field.Tag.Xls + `"`
                        //structTag = structTag + ` cell:"` + strconv.Itoa(cnt) + `"`
                        structTag = structTag + ` cell:"auto"`
                        //if i == 0 {
                        // Имя sheet на уровне поля имеет приоритет над Entity
                        if field.Tag.XlsSheet != "" && field.Tag.XlsSheet != "-" {
                            structTag = structTag + ` sheet:"` + field.Tag.XlsSheet + `"`
                        } else {
                            structTag = structTag + ` sheet:"` + entity.Tag.XlsSheet + `"`
                        }
                        //}
                    }
                } else {
                    structTag = structTag + ` title:"-"` // принудительно выключаем tag
                }

                if field.Tag.Expr != "" {
                    structTag = structTag + ` expr:"` + field.Tag.Expr + `"`
                }

                if field.Format != "" {
                    structTag = structTag + ` format:"` + field.Format + `"`
                }

            } // structTag

            structField := reflect.StructField{
                Name: field.Name,
                Type: field.reflectType,
                Tag:  reflect.StructTag(strings.TrimSpace(structTag)),
            }

            structFields = append(structFields, structField)
        }

        if len(errDetail) > 0 {
            myErr := _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - has incorrect filed type", entity.Name))
            myErr.Details = errDetail
            return nil, myErr
        }

        // Создадим тип структуры
        structType = reflect.StructOf(structFields)

        // для каждого поля найдем его индекс, будем использовать для быстрого доступа к значению поля в структуре
        for _, field := range entity.StructFields {
            if structField, ok := structType.FieldByName(field.Name); ok {
                field.indexMap[structType] = structField.Index
            } else {
                // поля можем не быть в структуре - это нормальная ситуация, если запрашивают не все поля
                //return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' not found - incorrect create reflect.StructOf", entity.Name, field.Name))
            }
        }

        return structType, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil {}", []interface{}{entity}).PrintfError()
}

func (entity *Entity) TypeCacheKey(prefix string, fields FieldsMap) string {
    if entity != nil {

        // Если запросили все поля fields == nil, то вернем ранее сохраненный ключ
        if prefix == TYPE_CACHE_KEY_PREFIX_ALL && fields == nil && entity.defTypeCacheKey != "" {
            return entity.defTypeCacheKey
        }

        // Если запросили все поля fields == nil, то вернем ранее сохраненный ключ
        if prefix == TYPE_CACHE_KEY_PREFIX_EMPTY_TAG && fields == nil && entity.defTypeCacheKeyEmptyTag != "" {
            return entity.defTypeCacheKeyEmptyTag
        }

        fieldSlice := make([]string, 0, len(entity.StructFields)+2)

        fieldSlice = append(fieldSlice, entity.Name)
        fieldSlice = append(fieldSlice, prefix)

        for _, field := range entity.StructFields {
            if fields != nil {
                if _, ok := fields[field.Name]; ok {
                    fieldSlice = append(fieldSlice, field.Name)
                }
            } else {
                fieldSlice = append(fieldSlice, field.Name)
            }
        }

        return strings.Join(fieldSlice, ",")
    }
    return ""
}

func (entity *Entity) NewStruct(fields FieldsMap, typeCacheKey string) (cacheHit bool, row *Object, err error) {
    if entity != nil {

        var structType reflect.Type

        // ищем определение структуры в cache
        structType, _, cacheHit = entity.TypeCache(typeCacheKey)

        if !cacheHit {

            // Создать тип структуры
            _log.Info("Not Found Entity Object Type Cache - create new one: entityName, typeCacheKey", entity.Name, typeCacheKey)
            newRowType, err := entity.StructOf(fields, false, true, true, true, true, true, false)
            if err != nil {
                return false, nil, err
            }

            // Использовать те типы, которые вернулись из кэша, могла возникнуть коллизия две горутины одновременно запросили новый тип
            structType, _ = entity.SetTypeCache(typeCacheKey, newRowType)
        } else {
            _log.Debug("Found Entity Object Type in Cache: entityName, typeCacheKey", entity.Name, typeCacheKey)
        }

        ptrValue := reflect.New(structType)

        row = newObject(entity, fields, ptrValue.Interface(), ptrValue, structType, false)

        return cacheHit, row, nil
    }
    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil {}", []interface{}{entity}).PrintfError()
}

func (entity *Entity) NewSlice(fields FieldsMap, typeCacheKey string) (cacheHit bool, slice *Object, err error) {
    if entity != nil {

        var sliceType reflect.Type
        var structType reflect.Type

        // ищем определение структуры в cache
        structType, sliceType, cacheHit = entity.TypeCache(typeCacheKey)

        if !cacheHit {

            // Создать тип структуры
            _log.Info("Not Found Entity Object Type Cache - create new one: entityName, typeCacheKey", entity.Name, typeCacheKey)
            newRowType, err := entity.StructOf(fields, false, true, true, true, true, true, false)
            if err != nil {
                return false, nil, err
            }

            // Использовать те типы, которые вернулись из кэша, могла возникнуть коллизия две горутины одновременно запросили новый тип
            structType, sliceType = entity.SetTypeCache(typeCacheKey, newRowType)
        } else {
            _log.Debug("Found Entity Object Type in Cache: entityName, typeCacheKey", entity.Name, typeCacheKey)
        }

        ptrValue := reflect.New(sliceType)

        slice = newObject(entity, fields, ptrValue.Interface(), ptrValue, structType, true)

        return cacheHit, slice, nil

    }
    return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil {}", []interface{}{entity}).PrintfError()
}

//func (entity *Entity) NewStructPtr(fields fieldsMap, key string) (cacheHit bool, rowPtr interface{}, rowType reflect.Type, err error) {
//	if entity != nil {
//
//		// ищем определение структуры в cache
//		rowType, _, cacheHit = entity.TypeCache(key)
//
//		if !cacheHit {
//
//			// Создать тип структуры
//			_log.Info("Not Found Entity Object Type Cache - create new one: entityName, key", entity.Name, key)
//			newRowType, err := entity.StructOf(fields, false, true, true, true, true, true, false)
//			if err != nil {
//				return false, nil, nil, err
//			}
//
//			// Использовать те типы, которые вернулись из кэша, могла возникнуть коллизия две горутины одновременно запросили новый тип
//			rowType, _ = entity.SetTypeCache(key, newRowType)
//		} else {
//			_log.Debug("Found Entity Object Type in Cache: entityName, key", entity.Name, key)
//		}
//
//		// Создать новый row
//		rowPtrValue := reflect.New(rowType)
//
//		return cacheHit, rowPtrValue.Interface(), rowType, nil
//	}
//	return false, nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil {}", []interface{}{entity}).PrintfError()
//}

//func (entity *Entity) StructFromPtr(fields fieldsMap, key string, structPtr interface{}) (cacheHit bool, row *Object, err error) {
//	if entity != nil && structPtr != nil {
//
//		var structType reflect.Type
//
//		// ищем определение структуры в cache
//		structType, _, cacheHit = entity.TypeCache(key)
//
//		if !cacheHit {
//
//			// Создать тип структуры
//			_log.Info("Not Found Entity Object Type Cache - create new one: entityName, key", entity.Name, key)
//			newRowType, err := entity.StructOf(fields, false, true, true, true, true, true, false)
//			if err != nil {
//				return false, nil, err
//			}
//
//			// Использовать те типы, которые вернулись из кэша, могла возникнуть коллизия две горутины одновременно запросили новый тип
//			structType, _ = entity.SetTypeCache(key, newRowType)
//		} else {
//			_log.Debug("Found Entity Object Type in Cache: entityName, key", entity.Name, key)
//		}
//
//		row = newObject(entity, fields, structPtr, reflect.ValueOf(structPtr), structType)
//
//		return cacheHit, row, nil
//	}
//	return false, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && structPtr != nil {}", []interface{}{entity, structPtr}).PrintfError()
//}

//func (entity *Entity) NewSlicePtr(fields fieldsMap, key string) (cacheHit bool, slicePtr interface{}, rowType reflect.Type, err error) {
//	if entity != nil {
//
//		var sliceType reflect.Type
//
//		// ищем определение структуры в cache
//		rowType, sliceType, cacheHit = entity.TypeCache(key)
//
//		if !cacheHit {
//
//			// Создать тип структуры
//			_log.Info("Not Found Entity Object Type Cache - create new one: entityName, key", entity.Name, key)
//			newRowType, err := entity.StructOf(fields, false, true, true, true, true, true, false)
//			if err != nil {
//				return false, nil, nil, err
//			}
//
//			// Использовать те типы, которые вернулись из кэша, могла возникнуть коллизия две горутины одновременно запросили новый тип
//			rowType, sliceType = entity.SetTypeCache(key, newRowType)
//		} else {
//			_log.Debug("Found Entity Object Type in Cache: entityName, key", entity.Name, key)
//		}
//
//		// Создать новый row
//		slicePtrValue := reflect.New(sliceType)
//
//		return cacheHit, slicePtrValue.Interface(), rowType, nil
//
//	}
//	return false, nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil {}", []interface{}{entity}).PrintfError()
//}

func (entity *Entity) SetTypeCache(key string, inRowType reflect.Type) (outRowType reflect.Type, outSliceType reflect.Type) {
    if entity != nil && entity.typeCache != nil {
        return entity.typeCache.Set(key, inRowType)
    }
    _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && entity.typeCache != nil {}", []interface{}{entity}).PrintfError()
    return nil, nil
}

func (entity *Entity) TypeCache(key string) (reflect.Type, reflect.Type, bool) {
    if entity != nil && entity.typeCache != nil {
        return entity.typeCache.Get(key)
    }
    _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if entity != nil && entity.typeCache != nil {}", []interface{}{entity}).PrintfError()
    return nil, nil, false
}

type TypeCacheEntry struct {
    sliceType reflect.Type // различные варианты структур, в зависимости от ограничения на поля
    rowType   reflect.Type // различные варианты структур, в зависимости от ограничения на поля
}

type TypeCache struct {
    cache map[string]*TypeCacheEntry // различные варианты структур, в зависимости от ограничения на поля

    mx sync.RWMutex
}

func NewTypeCache() *TypeCache {
    typeCache := &TypeCache{
        cache: make(map[string]*TypeCacheEntry),
    }

    return typeCache
}

func (typeCache *TypeCache) Set(key string, inRowType reflect.Type) (outRowType reflect.Type, outSliceType reflect.Type) {
    if typeCache != nil && typeCache.cache != nil && inRowType != nil {
        typeCache.mx.Lock()
        defer typeCache.mx.Unlock()

        // Однажды создав тип по ключу, его нельзя менять, иначе разные горутины могут пересоздать и нельзя будет копировать объекты
        entry, ok := typeCache.cache[key]
        if !ok {
            entry = &TypeCacheEntry{
                rowType:   inRowType,
                sliceType: reflect.SliceOf(inRowType),
            }
            typeCache.cache[key] = entry
        }

        return entry.rowType, entry.sliceType
    }
    return nil, nil
}

func (typeCache *TypeCache) Get(key string) (reflect.Type, reflect.Type, bool) {
    if typeCache != nil && typeCache.cache != nil {
        typeCache.mx.RLock()
        defer typeCache.mx.RUnlock()

        if entry, ok := typeCache.cache[key]; ok {
            return entry.rowType, entry.sliceType, ok
        }
    }
    return nil, nil, false
}
