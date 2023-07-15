package meta

import (
	"strings"
	"sync"

	"encoding/xml"
)

const ENTITY_NOT_FOUND = "ENTITY_NOT_FOUND"

type Entity struct {
	Type        interface{} `yaml:"-" json:"-" xml:"-"`                                                                // Тип сущности в виде пустого интерфейса - для настройки валидатора
	Status      string      `yaml:"status,omitempty" json:"status,omitempty" xml:"status,omitempty"`                   // Статус поля ENABLED, DEPRECATED, ...
	Name        string      `yaml:"name,omitempty" json:"name,omitempty" xml:"name,omitempty"`                         // Имя структуры для хранения сущности в программном коде
	InheritFrom string      `yaml:"inherit_from,omitempty" json:"inherit_from,omitempty" xml:"inherit_from,omitempty"` // Наследовать характеристики с другой сущности с возможностью переопределения
	SkipCache   bool        `yaml:"skip_cache,omitempty" json:"skip_cache,omitempty" xml:"skip_cache,omitempty"`       // Принудительно отключить Cache, по умолчанию включено

	Alias     Alias     `yaml:"alias,omitempty" json:"alias,omitempty" xml:"alias,omitempty"`                // Дополнительные имена, коды и описание
	DbStorage DbStorage `yaml:"db_storage,omitempty" json:"db_storage,omitempty" xml:"db_storage,omitempty"` // Параметры хранения в БД
	Tag       Tag       `yaml:"tag,omitempty" json:"tag,omitempty" xml:"tag,omitempty"`                      // Имена различных тегов для парсинга данных
	Modify    Modify    `yaml:"modify,omitempty" json:"modify,omitempty" xml:"modify,omitempty"`             // Разрешенные операции с сущностью

	Keys    Keys    `yaml:"keys,omitempty" json:"keys,omitempty" xml:"keys,omitempty"` // Ключи сущности
	PKKey   *Key    `yaml:"-" json:"-" xml:"-"`                                        // Первичный ключ сущности
	keysMap KeysMap // Ключи сущности - map для быстрого поиска

	References    References    `yaml:"references,omitempty" json:"references,omitempty" xml:"references,omitempty"` // Ссылки на родительские и дочерние сущности
	referencesMap ReferencesMap // Ссылки на родительские и дочерние сущности - map для быстрого поиска
	referencesBy  References    // TODO - Доделать - Кто ссылается на нас

	Fields    Fields    `yaml:"fields,omitempty" json:"fields,omitempty" xml:"fields,omitempty"` // Поля сущности, включая ссылки FK и отношения M:1
	fieldsMap FieldsMap // Поля сущности, включая ссылки FK и отношения M:1

	StructFields    Fields    `yaml:"-" json:"-" xml:"-"` // Поля сущности, только допустимые к обработке
	structFieldsMap FieldsMap // Поля сущности, только допустимые к обработке

	dbNameMap    FieldsMap // Для быстрого поиска и проверки дублей мета модели
	jsonNameMap  FieldsMap // Для быстрого поиска и проверки дублей мета модели
	xmlNameMap   FieldsMap // Для быстрого поиска и проверки дублей мета модели
	yamlNameMap  FieldsMap // Для быстрого поиска и проверки дублей мета модели
	xlsNameMap   FieldsMap // Для быстрого поиска и проверки дублей мета модели
	exprNameMap  FieldsMap // Для быстрого поиска и проверки дублей мета модели
	keyFieldsMap FieldsMap // Поля всех ключей сущности

	AssociationMap FieldsMap `yaml:"-" json:"-" xml:"-"` // Поля, которые имеют отношения 1:M
	CompositionMap FieldsMap `yaml:"-" json:"-" xml:"-"` // Поля, которые имеют отношения 1:M

	FieldsExpr Exprs `yaml:"-" json:"-" xml:"-"` // Формулы вычисления полей

	validationRules map[string]string // Правила проверки

	meta                    *Meta      // Метаданные в состав которых входит сущность
	typeCache               *TypeCache // кэш типов для создания объектов
	defTypeCacheKey         string     // ключ кэша для полного набора полей, включает через ',' все разрешенные поля
	defTypeCacheKeyEmptyTag string     // ключ кэша для полного набора полей (без tag), включает через ',' все разрешенные поля

	// Системные поля
	xmlNameField      *Field // специальное "XMLName" поле для парсинга XML
	validField        *Field // специальное поле для проверки, что данные валидные
	errorsField       *Field // специальное поле для записи ошибок валидации
	cacheInvalidField *Field // специальное поле для проверки, что данные в cache валидные
	mxField           *Field // специальное поле для RWMutex

	mx sync.RWMutex
}

var entityNotFound = Entity{
	Name: ENTITY_NOT_FOUND,
	Alias: Alias{
		DisplayName: "ENTITY_NOT_FOUND",
	},
	DbStorage: DbStorage{
		SchemaName: "ENTITY_NOT_FOUND",
		TableName:  "ENTITY_NOT_FOUND",
	},
	Tag: Tag{
		Db:   "ENTITY_NOT_FOUND",
		Json: "ENTITY_NOT_FOUND",
		Xml:  "ENTITY_NOT_FOUND",
		Yaml: "ENTITY_NOT_FOUND",
		Xls:  "ENTITY_NOT_FOUND",
	},
	fieldsMap: FieldsMap{
		FIELD_NOT_FOUND: &fieldNotFound,
	},
}

func (entity *Entity) addReferenceBy(ref *Reference) {
	if entity != nil && ref != nil {
		entity.referencesBy = append(entity.referencesBy, ref)
	}
}

func (entity *Entity) AddPkFieldsToMap(fieldsMap *FieldsMap) {
	if entity != nil && fieldsMap != nil {
		if entity.PKKey != nil {
			entity.PKKey.AddFieldsToMap(fieldsMap)
		}
	}
}

func (entity *Entity) AddSystemFieldsToMap(fieldsMap *FieldsMap) {
	if entity != nil && fieldsMap != nil {
		if entity.xmlNameField != nil {
			(*fieldsMap)[entity.xmlNameField.Name] = entity.xmlNameField
		}
		if entity.errorsField != nil {
			(*fieldsMap)[entity.errorsField.Name] = entity.errorsField
		}
		if entity.validField != nil {
			(*fieldsMap)[entity.validField.Name] = entity.validField
		}
		//if entity.cacheInvalidField != nil {
		//	(*fieldsMap)[entity.cacheInvalidField.Name] = entity.cacheInvalidField
		//}
		//if entity.mxField != nil {
		//	(*fieldsMap)[entity.mxField.Name] = entity.mxField
		//}
	}
}

func (entity *Entity) FieldsMap() FieldsMap {
	if entity != nil && entity.fieldsMap != nil {
		return entity.fieldsMap.Copy()
	}
	return nil
}

func (entity *Entity) StructFieldsMap() FieldsMap {
	if entity != nil && entity.structFieldsMap != nil {
		return entity.structFieldsMap.Copy()
	}
	return nil
}

func (entity *Entity) ValidationRulesType() (map[string]string, interface{}) {
	if entity != nil {
		//entity.mx.RLock()
		//defer entity.mx.RUnlock()

		return entity.validationRules, entity.Type
	}
	return nil, nil
}

func (entity *Entity) DefTypeCacheKey() string {
	if entity != nil {
		//entity.mx.RLock()
		//defer entity.mx.RUnlock()

		return entity.defTypeCacheKey
	}
	return ""
}

func (entity *Entity) DefTypeCacheKeyEmptyTag() string {
	if entity != nil {
		//entity.mx.RLock()
		//defer entity.mx.RUnlock()

		return entity.defTypeCacheKeyEmptyTag
	}
	return ""
}

func (entity *Entity) ValidationRules() map[string]string {
	if entity != nil {
		//entity.mx.RLock()
		//defer entity.mx.RUnlock()

		return entity.validationRules
	}
	return nil
}

func (entity *Entity) GetXMLName() *Field {
	if entity != nil {
		return entity.xmlNameField
	}
	return nil
}

func (entity *Entity) GetErrors() *Field {
	if entity != nil {
		return entity.errorsField
	}
	return nil
}

func (entity *Entity) GetTag(format string, useNameAsDefault bool) string {
	if entity != nil {
		tag := entity.Tag.GetTag(format)
		if tag == "" && useNameAsDefault {
			tag = entity.Name
		}

		return tag
	}
	return ""
}
func (entity *Entity) GetTagName(format string, useNameAsDefault bool) string {
	if entity != nil {
		tag := entity.Tag.GetName(format)
		if tag == "" && useNameAsDefault {
			tag = entity.Name
		}

		return tag
	}
	return ""
}

func (entity *Entity) GetXmlNameFromTag(useNameAsDefault bool) xml.Name {
	if entity != nil {

		xmlTag := entity.GetTag("xml", useNameAsDefault)
		if strings.ContainsAny(xmlTag, ">") {
			// Если указана вложенность элементов, то извлечь последний до >
			xmlTagIndex := strings.LastIndex(xmlTag, ">")
			if xmlTagIndex != -1 {
				xmlTag = xmlTag[xmlTagIndex+1:]
			}
		}
		return xml.Name{
			Local: xmlTag,
			Space: entity.GetTag("xmlSpace", false),
		}
	}
	return xml.Name{}
}

func (entity *Entity) FieldByTagName(format, tag string) *Field {
	if entity != nil {
		entity.mx.RLock()
		defer entity.mx.RUnlock()

		switch format {
		case "name":
			if entity.StructFields != nil {
				if field, ok := entity.structFieldsMap[tag]; ok {
					return field
				}
			}
		case "db":
			if entity.dbNameMap != nil {
				if field, ok := entity.dbNameMap[tag]; ok {
					return field
				}
			}
		case "json":
			if entity.jsonNameMap != nil {
				if field, ok := entity.jsonNameMap[tag]; ok {
					return field
				}
			}
		case "xml":
			if entity.xmlNameMap != nil {
				if field, ok := entity.xmlNameMap[tag]; ok {
					return field
				}
			}
		case "yaml":
			if entity.yamlNameMap != nil {
				if field, ok := entity.yamlNameMap[tag]; ok {
					return field
				}
			}
		case "xls":
			if entity.xlsNameMap != nil {
				if field, ok := entity.xlsNameMap[tag]; ok {
					return field
				}
			}
		case "expr":
			if entity.exprNameMap != nil {
				if field, ok := entity.exprNameMap[tag]; ok {
					return field
				}
			}
		default:
			return nil
		}
	}
	return nil
}

func (entity *Entity) fieldByNameUnsafe(fieldName string) *Field {
	if entity.fieldsMap != nil {
		return entity.fieldsMap.Get(fieldName)
	} else if entity.Fields != nil {
		return entity.Fields.getUnsafe(fieldName)
	} else {
		return nil
	}
}

func (entity *Entity) FieldByName(fieldName string) *Field {
	if entity != nil {
		entity.mx.RLock()
		defer entity.mx.RUnlock()

		return entity.fieldByNameUnsafe(fieldName)
	} else {
		return nil
	}
}

func (entity *Entity) FieldDisplayName(fieldName string) string {
	if entity != nil {
		entity.mx.RLock()
		defer entity.mx.RUnlock()

		return entity.fieldsMap.GetDisplayName(fieldName)
	} else {
		return FIELD_NOT_FOUND
	}
}

func (entity *Entity) FieldFullName(fieldName string) string {
	if entity != nil {
		entity.mx.RLock()
		defer entity.mx.RUnlock()

		return entity.fieldsMap.GetFullName(fieldName)
	} else {
		return FIELD_NOT_FOUND
	}
}

func (entity *Entity) KeyByName(name string) *Key {
	if entity != nil {
		if v, ok := entity.keysMap[name]; ok {
			return v
		} else {
			return nil
		}
	}
	return nil
}

func (entity *Entity) ReferenceByName(name string) *Reference {
	if entity != nil {
		if v, ok := entity.referencesMap[name]; ok {
			return v
		} else {
			return nil
		}
	}
	return nil
}

// AllKeyFieldsMap - ограниченный набор полей - только ключа
func (entity *Entity) AllKeyFieldsMap() FieldsMap {
	if entity != nil {
		return entity.keyFieldsMap
	}
	return nil
}

// PKFieldsMap - ограниченный набор полей - только PK
func (entity *Entity) PKFieldsMap() FieldsMap {
	if entity != nil {
		if entity.PKKey != nil {
			return entity.PKKey.fieldsMap
		}
	}
	return nil
}

// PKFieldsName - ограниченный набор полей - только PK
func (entity *Entity) PKFieldsName() []string {
	if entity != nil {
		if entity.PKKey != nil {
			return entity.PKKey.FieldsName
		}
	}
	return nil
}
