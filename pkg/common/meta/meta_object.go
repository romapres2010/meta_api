package meta

import (
    "reflect"
    "sync"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
)

type ObjectMap map[string]*Object

type Objects []*Object

type Object struct {
    //Key        string
    Entity       *Entity       // ссылка на сущность
    Fields       FieldsMap     // реальный список полей в объекте - может отличаться в меньшую сторону
    Value        interface{}   // указатель на struct или slice с данными
    PtrValue     *interface{}  // указатель на указатель struct или slice с данными - используется для кеширования
    ReflectValue reflect.Value // reflect.ValueOf(valPtr)
    StructType   reflect.Type  // тип struct или slice с данными
    IsSlice      bool          // признак, что объект является slice

    Objects        Objects   // для slice содержит массив объектов
    AssociationMap ObjectMap // ассоциации, повешенные на поля
    CompositionMap ObjectMap // композиции, повешенные на поля

    cacheInvalid bool         // один объект может кешироваться с разными ключами - признак используется для инвалидации значения в кэше
    mx           sync.RWMutex // блокировка объекта - используется для целостности по чтению из кэша и для инвалидации данных
}

func newObject(entity *Entity, fields FieldsMap, value interface{}, reflectValue reflect.Value, structType reflect.Type, isSlice bool) *Object {
    o := &Object{
        //Key:        key,
        Entity:       entity,
        StructType:   structType,
        Fields:       fields,
        Value:        value,
        PtrValue:     &value,
        ReflectValue: reflectValue,
        cacheInvalid: false,
        IsSlice:      isSlice,
    }

    //if len(entity.AssociationMap) > 0 {
    //	o.AssociationMap = make(ObjectMap, len(entity.AssociationMap))
    //}
    //
    //if len(entity.CompositionMap) > 0 {
    //	o.CompositionMap = make(ObjectMap, len(entity.CompositionMap))
    //}

    return o
}

func (o *Object) NewFromValue(value interface{}, isSlice bool) *Object {
    if o != nil && value != nil && o.Entity != nil {
        out := &Object{
            //Key:        key,
            Entity:       o.Entity,
            StructType:   o.StructType,
            Fields:       o.Fields,
            Value:        value,
            PtrValue:     &value,
            ReflectValue: reflect.ValueOf(value),
            cacheInvalid: false,
            IsSlice:      isSlice,
        }

        //if len(o.Entity.AssociationMap) > 0 {
        //	out.AssociationMap = make(ObjectMap, len(o.Entity.AssociationMap))
        //}
        //
        //if len(o.Entity.CompositionMap) > 0 {
        //	out.CompositionMap = make(ObjectMap, len(o.Entity.CompositionMap))
        //}
        return out
    }
    _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && value != nil {}", []interface{}{o, value}).PrintfError()
    return nil
}

func (o *Object) NewFromReflectValue(reflectValue reflect.Value, isSlice bool) *Object {
    if o != nil && o.Entity != nil {
        val := reflectValue.Interface()
        out := &Object{
            //Key:        key,
            Entity:       o.Entity,
            StructType:   o.StructType,
            Fields:       o.Fields,
            Value:        val,
            PtrValue:     &val,
            ReflectValue: reflectValue,
            cacheInvalid: false,
            IsSlice:      isSlice,
        }

        //if len(o.Entity.AssociationMap) > 0 {
        //	out.AssociationMap = make(ObjectMap, len(o.Entity.AssociationMap))
        //}
        //
        //if len(o.Entity.CompositionMap) > 0 {
        //	out.CompositionMap = make(ObjectMap, len(o.Entity.CompositionMap))
        //}
        return out
    }
    _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil {}", []interface{}{o}).PrintfError()
    return nil
}

func (o *Object) Copy(copyAssociation bool, copyComposition bool) *Object {
    if o != nil && o.Entity != nil {
        out := &Object{
            //Key:        key,
            Entity:       o.Entity,
            StructType:   o.StructType,
            Fields:       o.Fields,
            Value:        o.Value,
            PtrValue:     o.PtrValue,
            ReflectValue: o.ReflectValue,
            cacheInvalid: false,
            IsSlice:      o.IsSlice,
        }

        if copyAssociation && len(o.Entity.AssociationMap) > 0 {
            out.AssociationMap = make(ObjectMap, len(o.Entity.AssociationMap))
            for key, object := range o.AssociationMap {
                out.AssociationMap[key] = object
            }
        }

        if copyComposition && len(o.Entity.CompositionMap) > 0 {
            out.CompositionMap = make(ObjectMap, len(o.Entity.CompositionMap))
            for key, object := range o.CompositionMap {
                out.CompositionMap[key] = object
            }
        }

        return out
    }
    _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && o.Entity != nil {}", []interface{}{o}).PrintfError()
    return nil
}

func (o *Object) AppendObject(obj *Object) {
    if o != nil && obj != nil {
        o.Objects = append(o.Objects, obj)
    }
}

func (o *Object) SetAssociationUnsafe(field *Field, obj *Object) {
    if o != nil && field != nil && obj != nil {
        if o.AssociationMap == nil { // Создадим при первом использовании
            o.AssociationMap = make(ObjectMap, len(o.Entity.AssociationMap))
        }
        o.AssociationMap[field.Name] = obj
    }
}

func (o *Object) SetCompositionUnsafe(field *Field, obj *Object) {
    if o != nil && field != nil && obj != nil {
        if o.CompositionMap == nil { // Создадим при первом использовании
            o.CompositionMap = make(ObjectMap, len(o.Entity.CompositionMap))
        }
        o.CompositionMap[field.Name] = obj
    }
}

func (o *Object) Lock() {
    if o != nil {
        o.mx.Lock()
    }
}

func (o *Object) RLock() {
    if o != nil {
        o.mx.RLock()
    }
}

func (o *Object) Unlock() {
    if o != nil {
        o.mx.Unlock()
    }
}

func (o *Object) RUnlock() {
    if o != nil {
        o.mx.RUnlock()
    }
}

func (o *Object) CacheInvalid() bool {
    if o != nil {
        return o.cacheInvalid
    }
    return false
}

func (o *Object) SetCacheInvalid(cacheInvalid bool) {
    if o != nil {
        if o.cacheInvalid == cacheInvalid {
            return
        }

        //_log.Info("START - before lock")
        o.mx.Lock()
        //_log.Info("START - after lock")
        o.SetCacheInvalidUnsafe(cacheInvalid)
        o.mx.Unlock()
        //_log.Info("START - after Unlock")
    }
}

func (o *Object) SetCacheInvalidUnsafe(cacheInvalid bool) {
    if o != nil {
        o.cacheInvalid = cacheInvalid
    }
}
