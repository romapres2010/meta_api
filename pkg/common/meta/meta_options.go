package meta

// QueryOptions опции запроса
type QueryOptions map[string]string

func (opt *QueryOptions) Copy() (out QueryOptions) {
	if opt != nil {
		out = make(QueryOptions, len(*opt))

		for key, val := range *opt {
			out[key] = val
		}
		return out
	}
	return nil
}

// Options опции расчета
type Options struct {
	Entity           *Entity              // Обрабатываемая сущность
	FromEntity       *Entity              // Сущность из которой конвертировать
	NameFormat       string               // [name_format] формат именования полей в параметрах запроса 'json', 'yaml', 'xml', 'xsl', 'name'
	OutFormat        string               // [out_format] формат вывода результата 'json', 'yaml', 'xml', 'xsl'
	TxExternal       uint64               // [tx] идентификатор внешней транзакции
	SkipCache        bool                 // [skip_cache] принудительно считать из внешнего источника
	UseCache         bool                 // [use_cache] принудительно использовать кеширование - имеет приоритет над skip_cache
	EmbedError       bool                 // [embed_error] встраивать отдельные типы некритичных ошибок в текст ответа
	CascadeUp        int                  // [cascade_up] сколько уровней вверх по FK
	CascadeDown      int                  // [cascade_down] сколько уровней вниз по FK
	IgnoreExtraField bool                 // [ignore_extra_field] игнорировать лишние поля в параметрах запроса
	Validate         bool                 // [validate] проверка данных
	OutTrace         bool                 // [out_trace] вывод трассировки
	MultiRow         bool                 // [multi_row] признак многострочной обработки
	StaticFiltering  bool                 // [filter] признак статической фильтрации
	DbOrder          string               // [db_order] последовательность сортировки строк в ответе
	DbWhere          string               // [db_where] фраза where для встраивания в запрос
	DbLimit          string               // [db_limit] ограничение на выборку данных в запросе
	DbOffset         string               // [db_offset] сдвиг строки, с которой начать выводить данные в запросе
	DbFieldsWhere    map[string]string    // Доп фильтрация по полям
	KeepLock         bool                 // признак блокировать данные в cache
	Fields           FieldsMap            // Ограничение на обрабатываемые поля
	FilterExpr       *Expr                // правило фильтрации текущего объекта
	FilterRefExprs   map[*Reference]*Expr // правила фильтрации вложенных Reference
	QueryOptions     QueryOptions         // опции запроса
	QueryOptionsDown QueryOptions         // опции запроса для проброса ниже
	Global           *GlobalOptions       // глобальные опции расчета
}

// GlobalOptions глобальные опции расчета
type GlobalOptions struct {
	NameFormat       string // [name_format] формат именования полей в параметрах запроса 'json', 'yaml', 'xml', 'xsl', 'name'
	OutFormat        string // [out_format] формат вывода результата 'json', 'yaml', 'xml', 'xsl'
	TxExternal       uint64 // [tx] идентификатор внешней транзакции
	SkipCache        bool   // [skip_cache] принудительно считать из внешнего источника
	UseCache         bool   // [use_cache] принудительно использовать кеширование - имеет приоритет над skip_cache
	EmbedError       bool   // [embed_error] встраивать отдельные типы некритичных ошибок в текст ответа
	IgnoreExtraField bool   // [ignore_extra_field] игнорировать лишние поля в параметрах запроса
	Validate         bool   // [validate] проверка данных
	OutTrace         bool   // [out_trace] вывод трассировки
	MultiRow         bool   // [multi_row] признак многострочной обработки
	StaticFiltering  bool   // [filter] признак статической фильтрации
	KeepLock         bool   // признак блокировать данные в cache
}
