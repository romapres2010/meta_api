package meta

import (
	"reflect"
	"sync"

	"encoding/xml"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
)

type ObjectReferenceMap map[*Reference]*Object

type Objects []*Object

type Object struct {
	//Key        string
	Entity       *Entity       // ссылка на сущность
	Fields       FieldsMap     // реальный список полей в объекте - может отличаться в меньшую сторону
	Value        interface{}   // указатель на struct или slice с данными
	PtrValue     *interface{}  // указатель на указатель struct или slice с данными - используется для кеширования
	ReflectValue reflect.Value // reflect.ValueOf(valPtr)
	StructType   reflect.Type  // тип struct или slice с данными // TODO - отказаться для экономии памяти
	IsSlice      bool          // признак, что объект является slice
	Options      *Options      // Опции, на которых был построен объект

	Objects        Objects            // для slice содержит массив объектов
	AssociationMap ObjectReferenceMap // ассоциации, повешенные на поля
	CompositionMap ObjectReferenceMap // композиции, повешенные на поля

	cacheInvalid bool         // один объект может кешироваться с разными ключами - признак используется для инвалидации значения в кэше
	mx           sync.RWMutex // блокировка объекта - используется для целостности по чтению из кэша и для инвалидации данных
}

// Options опции расчета
type Options struct {
	TxExternalId    uint64               // [tx] идентификатор внешней транзакции
	SkipCache       bool                 // [skip_cache] принудительно считать из внешнего источника
	UseCache        bool                 // [use_cache] принудительно использовать кеширование - имеет приоритет над skip_cache
	EmbedError      bool                 // [embed_error] встраивать отдельные типы некритичных ошибок в текст ответа
	Validate        bool                 // [validate] проверка данных
	OutTrace        bool                 // [out_trace] вывод трассировки
	MultiRow        bool                 // [multi_row] признак многострочной обработки
	StaticFiltering bool                 // [filter] признак статической фильтрации
	KeepLock        bool                 // признак блокировать данные в cache
	FilterExpr      *Expr                // правило фильтрации текущего объекта
	FilterRefExprs  map[*Reference]*Expr // правила фильтрации вложенных Reference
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

	//if len(entity.associationMap) > 0 {
	//	o.associationMap = make(ObjectReferenceMap, len(entity.associationMap))
	//}
	//
	//if len(entity.compositionMap) > 0 {
	//	o.compositionMap = make(ObjectReferenceMap, len(entity.compositionMap))
	//}

	return o
}

func (o *Object) NewFromPtrValue(ptrValue *interface{}, isSlice bool) *Object {
	if o != nil && ptrValue != nil && o.Entity != nil {
		out := &Object{
			//Key:        key,
			Entity:       o.Entity,
			StructType:   o.StructType,
			Fields:       o.Fields,
			Value:        *ptrValue,
			PtrValue:     ptrValue,
			ReflectValue: reflect.ValueOf(*ptrValue),
			cacheInvalid: false,
			IsSlice:      isSlice,
			Options:      o.Options,
		}

		//if len(o.Entity.associationMap) > 0 {
		//	out.associationMap = make(ObjectReferenceMap, len(o.Entity.associationMap))
		//}
		//
		//if len(o.Entity.compositionMap) > 0 {
		//	out.compositionMap = make(ObjectReferenceMap, len(o.Entity.compositionMap))
		//}
		return out
	}
	_err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && ptrValue != nil {}", []interface{}{o, ptrValue}).PrintfError()
	return nil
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
			Options:      o.Options,
		}

		//if len(o.Entity.associationMap) > 0 {
		//	out.associationMap = make(ObjectReferenceMap, len(o.Entity.associationMap))
		//}
		//
		//if len(o.Entity.compositionMap) > 0 {
		//	out.compositionMap = make(ObjectReferenceMap, len(o.Entity.compositionMap))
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
			Options:      o.Options,
		}

		//if len(o.Entity.associationMap) > 0 {
		//	out.associationMap = make(ObjectReferenceMap, len(o.Entity.associationMap))
		//}
		//
		//if len(o.Entity.compositionMap) > 0 {
		//	out.compositionMap = make(ObjectReferenceMap, len(o.Entity.compositionMap))
		//}
		return out
	}
	_err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil {}", []interface{}{o}).PrintfError()
	return nil
}

func (o *Object) PKValue() []interface{} {
	if o != nil && o.Entity != nil {
		if o.Entity.PKKey() != nil {
			values, err := o.Entity.KeyFieldsValue(o.Entity.PKKey(), o)
			if err != nil {
				return nil
			}
			return values
		}
	}
	return nil
}

func (o *Object) FieldReflectValue(field *Field) (value reflect.Value, err error) {
	if o != nil && o.Entity != nil {
		return o.Entity.FieldValue(field, o)
	}
	return reflect.Value{}, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && o.Entity != nil {}", []interface{}{o}).PrintfError()
}

func (o *Object) SetErrorValue(errors *_err.Errors) (err error) {
	if o != nil && o.Entity != nil {
		if err = o.Entity.SetErrorValue(o, errors); err != nil {
			myErr := _err.WithCauseTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, err)
			myErr.Errors = *errors
			return myErr
		}
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && o.Entity != nil {}", []interface{}{o}).PrintfError()
}

func (o *Object) SetXmlNameValueSlice(xmlName xml.Name) (err error) {
	if o != nil && o.Entity != nil {
		return o.Entity.SetXmlNameValueSlice(o, xmlName)
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && o.Entity != nil {}", []interface{}{o}).PrintfError()
}

func (o *Object) SetXmlNameValue(xmlName xml.Name) (err error) {
	if o != nil && o.Entity != nil {
		return o.Entity.SetXmlNameValue(o, xmlName)
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && o.Entity != nil {}", []interface{}{o}).PrintfError()
}

func (o *Object) SetFieldValue(field *Field, val reflect.Value) (err error) {
	if o != nil && o.Entity != nil {
		return o.Entity.SetFieldValue(field, o, val)
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && o.Entity != nil {}", []interface{}{o}).PrintfError()
}

func (o *Object) KeyFieldsValue(key *Key) (values []interface{}, err error) {
	if o != nil && o.Entity != nil {
		return o.Entity.KeyFieldsValue(key, o)
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && o.Entity != nil {}", []interface{}{o}).PrintfError()
}

func (o *Object) ReferenceFieldsValue(reference *Reference) (values []interface{}, err error) {
	if o != nil && o.Entity != nil {
		return o.Entity.ReferenceFieldsValue(reference, o)
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && o.Entity != nil {}", []interface{}{o}).PrintfError()
}

func (o *Object) SetXmlNameValueFromTag() (err error) {
	if o != nil && o.Entity != nil {
		return o.Entity.SetXmlNameValueFromTag(o)
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && o.Entity != nil {}", []interface{}{o}).PrintfError()
}

func (o *Object) SetXmlNameValueFromTagSlice() (err error) {
	if o != nil && o.Entity != nil {
		return o.Entity.SetXmlNameValueFromTagSlice(o)
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && o.Entity != nil {}", []interface{}{o}).PrintfError()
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

		if copyAssociation && len(o.Entity.associationMap) > 0 {
			out.AssociationMap = make(ObjectReferenceMap, len(o.AssociationMap))
			for key, object := range o.AssociationMap {
				out.AssociationMap[key] = object
			}
		}

		if copyComposition && len(o.Entity.compositionMap) > 0 {
			out.CompositionMap = make(ObjectReferenceMap, len(o.CompositionMap))
			for key, object := range o.CompositionMap {
				out.CompositionMap[key] = object
			}
		}

		return out
	}
	_err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && o.Entity != nil {}", []interface{}{o}).PrintfError()
	return nil
}

func (o *Object) CopyAssociationFrom(from *Object) {
	if o != nil && o.Entity != nil {
		if len(from.Entity.associationMap) > 0 && len(from.AssociationMap) > 0 {
			o.AssociationMap = make(ObjectReferenceMap, len(from.AssociationMap))
			for key, object := range from.AssociationMap {
				o.AssociationMap[key] = object
			}
		}
		return
	}
	_err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && o.Entity != nil {}", []interface{}{o}).PrintfError()
}

func (o *Object) CopyCompositionFrom(from *Object) {
	if o != nil && o.Entity != nil {
		if len(from.Entity.compositionMap) > 0 && len(from.CompositionMap) > 0 {
			o.CompositionMap = make(ObjectReferenceMap, len(from.CompositionMap))
			for key, object := range from.CompositionMap {
				o.CompositionMap[key] = object
			}
		}
		return
	}
	_err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && o.Entity != nil {}", []interface{}{o}).PrintfError()
}

func (o *Object) ClearObjects() {
	if o != nil {
		o.Objects = make(Objects, 0)
	}
}

func (o *Object) AppendObject(obj *Object) {
	if o != nil && obj != nil {
		o.Objects = append(o.Objects, obj)
	}
}

func (o *Object) SetAssociationUnsafe(field *Field, obj *Object) error {
	if o != nil && field != nil && obj != nil && field.reference != nil {
		if o.AssociationMap == nil { // Создадим при первом использовании
			o.AssociationMap = make(ObjectReferenceMap, len(o.Entity.associationMap))
		}
		o.AssociationMap[field.reference] = obj
		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && field != nil && obj != nil && field.reference != nil {}", []interface{}{o, field, obj}).PrintfError()
}

func (o *Object) SetCompositionUnsafe(field *Field, obj *Object) error {
	if o != nil && field != nil && obj != nil && field.reference != nil {
		if o.CompositionMap == nil { // Создадим при первом использовании
			o.CompositionMap = make(ObjectReferenceMap, len(o.Entity.compositionMap))
		}
		o.CompositionMap[field.reference] = obj
		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if o != nil && field != nil && obj != nil && field.reference != nil {}", []interface{}{o, field, obj}).PrintfError()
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
