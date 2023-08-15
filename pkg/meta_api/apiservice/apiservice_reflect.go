package apiservice

import (
    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
)

func (s *Service) newSlice(requestID uint64, entity *_meta.Entity, fieldsMap _meta.FieldsMap, typeCacheKey string, processOptions *_meta.Options, len, cap int) (slice *_meta.Object, err error) {
    if s != nil && entity != nil {

        cacheHit := false

        // Создать новый объект - возврат указателя и признак был ли тип в cache
        if cacheHit, slice, err = entity.NewSlice(fieldsMap, typeCacheKey, len, cap); err != nil {
            return nil, err
        }
        slice.Options = processOptions

        // регистрируем правило на созданный тип структуры если его еще не было в cache
        if !cacheHit {
            rules := entity.ValidationRules()
            s.validator.RegisterValidationRules(rules, slice.Value)
            _log.Debug("RegisterValidationRules: externalId, entity.Name, entity.Type, rules", requestID, entity.Name, slice.StructType.String(), rules)
        }

        return slice, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}

func (s *Service) newSliceAll(requestID uint64, entity *_meta.Entity, processOptions *_meta.Options, len, cap int) (slice *_meta.Object, err error) {
    if s != nil && entity != nil {
        return s.newSlice(requestID, entity, nil, entity.DefTypeCacheKey(), processOptions, len, cap)
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}

func (s *Service) newSliceRestrict(requestID uint64, entity *_meta.Entity, fieldsMap _meta.FieldsMap, processOptions *_meta.Options, len, cap int) (slice *_meta.Object, err error) {
    if s != nil && entity != nil {

        if fieldsMap != nil {
            entity.AddPkFieldsToMap(&fieldsMap)     // Ключевые поля PK всегда выводим
            entity.AddSystemFieldsToMap(&fieldsMap) // Добавим системные поля
        }

        typeCacheKey := entity.TypeCacheKey(_meta.TYPE_CACHE_KEY_PREFIX_ALL, fieldsMap)

        slice, err = s.newSlice(requestID, entity, fieldsMap, typeCacheKey, processOptions, len, cap)
        if err != nil {
            return nil, err
        }

        return slice, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}

func (s *Service) newRow(requestID uint64, entity *_meta.Entity, fieldsMap _meta.FieldsMap, typeCacheKey string, processOptions *_meta.Options) (row *_meta.Object, err error) {
    if s != nil && entity != nil {

        cacheHit := false

        // Создать новый объект - возврат указателя и признак был ли тип в cache
        cacheHit, row, err = entity.NewStruct(fieldsMap, typeCacheKey)
        if err != nil {
            return nil, err
        }
        row.Options = processOptions

        // регистрируем правило на созданный тип структуры если его еще не было в cache
        if !cacheHit {
            rules := entity.ValidationRules()
            s.validator.RegisterValidationRules(rules, row.Value)
            _log.Debug("RegisterValidationRules: externalId, entity.Name, entity.Type, rules", requestID, entity.Name, row.StructType.String(), rules)
        }

        return row, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}

func (s *Service) newRowAll(requestID uint64, entity *_meta.Entity, processOptions *_meta.Options) (row *_meta.Object, err error) {
    if s != nil && entity != nil {
        return s.newRow(requestID, entity, nil, entity.DefTypeCacheKey(), processOptions)
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}

func (s *Service) newRowAllEmptyTag(requestID uint64, entity *_meta.Entity, processOptions *_meta.Options) (row *_meta.Object, err error) {
    if s != nil && entity != nil {
        return s.newRow(requestID, entity, nil, entity.DefTypeCacheKeyEmptyTag(), processOptions)
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}

func (s *Service) newRowRestrict(requestID uint64, entity *_meta.Entity, fieldsMap _meta.FieldsMap, processOptions *_meta.Options) (row *_meta.Object, err error) {
    if s != nil && entity != nil {

        if fieldsMap != nil {
            entity.AddPkFieldsToMap(&fieldsMap)     // Ключевые поля PK всегда выводим
            entity.AddSystemFieldsToMap(&fieldsMap) // Добавим системные поля
        }

        typeCacheKey := entity.TypeCacheKey(_meta.TYPE_CACHE_KEY_PREFIX_ALL, fieldsMap)

        row, err = s.newRow(requestID, entity, fieldsMap, typeCacheKey, processOptions)
        if err != nil {
            return nil, err
        }

        return row, nil
    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
}

//func (s *Service) newSlicePtr(requestID uint64, entity *_meta.Entity, fieldsMap _meta.fieldsMap, key string) (slicePtr interface{}, sliceType reflect.Type, err error) {
//	if s != nil && entity != nil {
//
//		// Создать новый объект - возврат указателя и признак был ли тип в cache
//		_, slicePtr, sliceType, err = entity.NewSlicePtr(fieldsMap, key)
//		if err != nil {
//			return nil, nil, err
//		}
//
//		return slicePtr, sliceType, nil
//	}
//	return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
//}

//func (s *Service) newSlicePtrAll(requestID uint64, entity *_meta.Entity) (slicePtr interface{}, sliceType reflect.Type, err error) {
//	if s != nil && entity != nil {
//		return s.newSlicePtr(requestID, entity, nil, entity.DefTypeCacheKey())
//	}
//	return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
//}

//func (s *Service) newSlicePtrRestrict(requestID uint64, entity *_meta.Entity, fieldsMap _meta.fieldsMap) (slicePtr interface{}, sliceType reflect.Type, err error) {
//	if s != nil && entity != nil {
//
//		if fieldsMap != nil {
//			entity.AddPkFieldsToMap(&fieldsMap)     // Ключевые поля PK всегда выводим
//			entity.AddSystemFieldsToMap(&fieldsMap) // Добавим системные поля
//		}
//
//		resultCacheKey := entity.TypeCacheKey(fieldsMap)
//
//		slicePtr, sliceType, err = s.newSlicePtr(requestID, entity, fieldsMap, resultCacheKey)
//		if err != nil {
//			return nil, nil, err
//		}
//
//		return slicePtr, sliceType, nil
//	}
//	return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
//}

//func (s *Service) rowFromPtr(requestID uint64, entity *_meta.Entity, fieldsMap _meta.fieldsMap, key string, rowPtr interface{}) (row *_meta.Object, err error) {
//	if s != nil && entity != nil && rowPtr != nil {
//
//		cacheHit := false
//
//		// Создать новый объект - возврат указателя и признак был ли тип в cache
//		cacheHit, row, err = entity.StructFromPtr(fieldsMap, key, rowPtr)
//		if err != nil {
//			return nil, err
//		}
//
//		// регистрируем правило на созданный тип структуры если его еще не было в cache
//		if !cacheHit {
//			//row := reflect.Indirect(reflect.ValueOf(rowPtr)).Interface() // собственно структура
//			rules := entity.ValidationRules()
//			s.validator.RegisterValidationRules(rules, row.Val)
//			_log.Debug("RegisterValidationRules: externalId, entity.Name, entity.Type, rules", requestID, entity.Name, row.StructType.String(), rules)
//		}
//
//		return row, nil
//	}
//	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil && rowPtr != nil {}", []interface{}{s, entity, rowPtr}).PrintfError()
//}

//func (s *Service) newRowPtr(requestID uint64, entity *_meta.Entity, fieldsMap _meta.fieldsMap, key string) (rowPtr interface{}, rowType reflect.Type, err error) {
//	if s != nil && entity != nil {
//
//		var cacheHit = false
//
//		// Создать новый объект - возврат указателя и признак был ли тип в cache
//		cacheHit, rowPtr, rowType, err = entity.NewStructPtr(fieldsMap, key)
//		if err != nil {
//			return nil, nil, err
//		}
//
//		// регистрируем правило на созданный тип структуры если его еще не было в cache
//		if !cacheHit {
//			row := reflect.Indirect(reflect.ValueOf(rowPtr)).Interface() // собственно структура
//			rules := entity.ValidationRules()
//			s.validator.RegisterValidationRules(rules, row)
//			_log.Debug("RegisterValidationRules: externalId, entity.Name, entity.Type, rules", requestID, entity.Name, reflect.TypeOf(row), rules)
//		}
//
//		return rowPtr, rowType, nil
//	}
//	return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
//}

//func (s *Service) rowFromPtrAll(requestID uint64, entity *_meta.Entity, rowPtr interface{}) (row *_meta.Object, err error) {
//	if s != nil && entity != nil && rowPtr != nil {
//		return s.rowFromPtr(requestID, entity, nil, entity.DefTypeCacheKey(), rowPtr)
//	}
//	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
//}

//func (s *Service) newRowPtrAll(requestID uint64, entity *_meta.Entity) (rowPtr interface{}, rowType reflect.Type, err error) {
//	if s != nil && entity != nil {
//		return s.newRowPtr(requestID, entity, nil, entity.DefTypeCacheKey())
//	}
//	return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil && rowPtr != nil {}", []interface{}{s, entity, rowPtr}).PrintfError()
//}

//func (s *Service) newRowPtrRestrict(requestID uint64, entity *_meta.Entity, fieldsMap _meta.fieldsMap) (rowPtr interface{}, rowType reflect.Type, err error) {
//	if s != nil && entity != nil {
//
//		if fieldsMap != nil {
//			entity.AddPkFieldsToMap(&fieldsMap)     // Ключевые поля PK всегда выводим
//			entity.AddSystemFieldsToMap(&fieldsMap) // Добавим системные поля
//		}
//
//		resultCacheKey := entity.TypeCacheKey(fieldsMap)
//
//		rowPtr, rowType, err = s.newRowPtr(requestID, entity, fieldsMap, resultCacheKey)
//		if err != nil {
//			return nil, nil, err
//		}
//
//		return rowPtr, rowType, nil
//	}
//	return nil, nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
//}

//func (s *Service) rowFromPtrRestrict(requestID uint64, entity *_meta.Entity, fieldsMap _meta.fieldsMap, rowPtr interface{}) (row *_meta.Object, err error) {
//	if s != nil && entity != nil && rowPtr != nil {
//
//		if fieldsMap != nil {
//			entity.AddPkFieldsToMap(&fieldsMap)     // Ключевые поля PK всегда выводим
//			entity.AddSystemFieldsToMap(&fieldsMap) // Добавим системные поля
//		}
//
//		resultCacheKey := entity.TypeCacheKey(fieldsMap)
//
//		row, err = s.rowFromPtr(requestID, entity, fieldsMap, resultCacheKey, rowPtr)
//		if err != nil {
//			return nil, err
//		}
//
//		return row, nil
//	}
//	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if s != nil && entity != nil {}", []interface{}{s, entity}).PrintfError()
//}
