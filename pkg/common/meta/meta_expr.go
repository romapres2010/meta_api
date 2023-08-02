package meta

import (
	"fmt"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	"reflect"
	"strings"
	"time"

	"github.com/antonmedv/expr"
	"github.com/antonmedv/expr/vm"
	"github.com/google/uuid"
	"gopkg.in/guregu/null.v4"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
)

type ExprType string

const (
	EXPR_CALCULATE ExprType = "Calculate"
	EXPR_VALIDATE  ExprType = "Validate"
	EXPR_FILTER    ExprType = "Filter"
	EXPR_COPY      ExprType = "CopyField"
	EXPR_CONVERT   ExprType = "Convert"
)

// TODO - заменить на битовую матрицу
type ExprAction string

const (
	EXPR_ACTION_ALL        ExprAction = "ALL"
	EXPR_ACTION_GET        ExprAction = "GET"        // Срабатывает POST_GET и INSIDE_GET
	EXPR_ACTION_INSIDE_GET ExprAction = "INSIDE_GET" // Срабатывает в самом конце извлечение полного дерева сущностей
	EXPR_ACTION_POST_GET   ExprAction = "POST_GET"   // Срабатывает после извлечения данных из кэша или внешнего источника по данной сущности
	EXPR_ACTION_PUT        ExprAction = "PUT"
	EXPR_ACTION_PRE_PUT    ExprAction = "PRE_PUT"  // Срабатывает перед началом вставки на данных исходной записи
	EXPR_ACTION_POST_PUT   ExprAction = "POST_PUT" // Срабатывает после вставки на данных вставленной записи
)

type Exprs []*Expr

func (exs *Exprs) copyFrom(exsFrom Exprs, overwrite bool) {
	if exsFrom != nil {

		if overwrite {
			// Удалить все существующие и записать сверху
			exsTo := make(Exprs, 0, len(exsFrom))

			for _, exFrom := range exsFrom {
				if exFrom != nil {
					exTo := &Expr{}
					exTo.copyFrom(exFrom, true)
					exsTo = append(exsTo, exTo)
				}
			}

			// TODO - дублирование при повторной инициации
			*(exs) = exsTo
		} else {
			// Дописать новые
			for _, exFrom := range exsFrom {
				if exFrom != nil {
					exTo := &Expr{}
					exTo.copyFrom(exFrom, true)
					*(exs) = append(*(exs), exTo)
				}
			}
		}
	}
}

// Expr - вычисляемое выражение
type Expr struct {
	Status     string     `yaml:"status" json:"status" xml:"status"`                               // Статус поля ENABLED, DEPRECATED, ...
	Name       string     `yaml:"name,omitempty" json:"name,omitempty" xml:"name,omitempty"`       // Имя выражения
	Type       ExprType   `yaml:"type,omitempty" json:"type,omitempty" xml:"type,omitempty"`       // Тип выражения
	Action     ExprAction `yaml:"action,omitempty" json:"action,omitempty" xml:"action,omitempty"` // В каких условиях срабатывает выражение
	Code       string     `yaml:"code,omitempty" json:"code,omitempty" xml:"code,omitempty"`       // Текст выражения
	FieldsName []string   `yaml:"fields,omitempty" json:"fields,omitempty" xml:"fields,omitempty"` // Поля сущности, участвующие в выражении

	entity       *Entity     // Сущность поля к которой относится выражение
	field        *Field      // Поле к которой относится выражение
	fields       Fields      // Поля выражения, после разбора
	fieldsMap    FieldsMap   // Поля выражения, после разбора для быстрого поиска
	fieldsString string      // Форматированный список полей выражения для вывода в логи и ошибки
	isInit       bool        // признак, что инициация успешная
	program      *vm.Program // Скомпилированное выражение
}

func (ex *Expr) clearInternal() {
	if ex != nil {
		ex.field = nil
		ex.fields = nil
		ex.fieldsMap = nil
		ex.fieldsString = ""
		ex.program = nil
		ex.isInit = false
	}
}

func (ex *Expr) copyFrom(from *Expr, overwrite bool) {
	if from != nil {
		if ex.Status == "" || overwrite {
			ex.Status = from.Status
		}

		if ex.Name == "" || overwrite {
			ex.Name = from.Name
		}

		if ex.Type == "" || overwrite {
			ex.Type = from.Type
		}

		if ex.Action == "" || overwrite {
			ex.Action = from.Action
		}

		if ex.Code == "" || overwrite {
			ex.Code = from.Code
		}

		if len(ex.FieldsName) == 0 || overwrite {
			ex.FieldsName = from.FieldsName
		}

		ex.clearInternal()
	}
}

func (ex *Expr) Entity() *Entity {
	if ex != nil {
		return ex.entity
	}
	return nil
}

func (ex *Expr) Field() *Field {
	if ex != nil {
		return ex.field
	}
	return nil
}

func nullString() null.String {
	var val null.String
	return val
}

func nullFloat() null.Float {
	var val null.Float
	return val
}

func nullInt() null.Int {
	var val null.Int
	return val
}

func nullBool() null.Bool {
	var val null.Bool
	return val
}

func nullTime() null.Time {
	var val null.Time
	return val
}

func nullTimeNow() null.Time {
	return null.TimeFrom(time.Now())
}

func timeNow() time.Time {
	return time.Now()
}

func newUUID() uuid.UUID {
	return uuid.New()
}

func ptrEmptyUUID() *uuid.UUID {
	//uuidVal := uuid.UUID{}
	return nil
}

func emptyUUID() uuid.UUID {
	uuidVal := uuid.UUID{}
	return uuidVal
}

func ptrNewUUID() *uuid.UUID {
	uuidVal := uuid.New()
	return &uuidVal
}

func ptrUUID(uuidValFrom *uuid.UUID) *uuid.UUID {
	if uuidValFrom != nil {
		return uuidValFrom
	} else {
		uuidVal := uuid.New()
		return &uuidVal
	}
}

func (ex *Expr) init(entity *Entity, field *Field) (err error) {
	if entity != nil {

		ex.entity = entity // TODO - определить место присвоения

		var baseFieldName string

		if ex.Name == "" {
			return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Expression '%s' - empty 'name'", ex.entity.Name, ex.Name))
		}

		if ex.Status == "" {
			return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Expression '%s' - empty 'status'", ex.entity.Name, ex.Name))
		}

		if field != nil {
			ex.field = field
			baseFieldName = field.Name // Выражение может быть привязано к сущности в целом
		}

		if ex.Type != EXPR_CALCULATE && ex.Type != EXPR_VALIDATE && ex.Type != EXPR_FILTER && ex.Type != EXPR_COPY && ex.Type != EXPR_CONVERT {
			return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - incorrect 'type' '%s'", ex.entity.Name, baseFieldName, ex.Name, ex.Type))
		}

		if ex.Action != EXPR_ACTION_ALL && ex.Action != EXPR_ACTION_GET && ex.Action != EXPR_ACTION_POST_GET && ex.Action != EXPR_ACTION_INSIDE_GET && ex.Action != EXPR_ACTION_PUT && ex.Action != EXPR_ACTION_PRE_PUT && ex.Action != EXPR_ACTION_POST_PUT {
			return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - incorrect 'action' '%s'", ex.entity.Name, baseFieldName, ex.Name, ex.Action))
		}

		if ex.Code == "" {
			return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("field '%s' field '%s' Expression ['%s'] - code", ex.entity.Name, baseFieldName, ex.Name))
		}

		if ex.Name == "" {
			ex.Name = ex.Code // В качестве имени используем собственно выражение
		}

		if ex.Code != "-" { // Не требуется настраивать компилятор

			// TODO - вынести все глобальные опции отдельно
			TimeNow := expr.Function(
				"TimeNow",
				func(params ...any) (any, error) {
					return timeNow(), nil
				},
				timeNow,
			)

			NullTimeNow := expr.Function(
				"NullTimeNow",
				func(params ...any) (any, error) {
					return nullTimeNow(), nil
				},
				nullTimeNow,
			)

			PtrNewUUID := expr.Function(
				"PtrNewUUID",
				func(params ...any) (any, error) {
					return ptrNewUUID(), nil
				},
				ptrNewUUID,
			)

			PtrUUID := expr.Function(
				"PtrUUID",
				func(params ...any) (any, error) {
					if val, ok := params[0].(*uuid.UUID); !ok {
						return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - computation error - incorrect argument type, recieved '%s', expected '%s'", ex.entity.Name, baseFieldName, ex.Name, reflect.ValueOf(params[0]).Type().String(), reflect.TypeOf((*uuid.UUID)(nil)).String())).PrintfError()
					} else {
						return ptrUUID(val), nil
					}
				},
				ptrUUID,
			)

			PtrEmptyUUID := expr.Function(
				"PtrEmptyUUID",
				func(params ...any) (any, error) {
					return ptrEmptyUUID(), nil
				},
				ptrEmptyUUID,
			)

			EmptyUUID := expr.Function(
				"EmptyUUID",
				func(params ...any) (any, error) {
					return emptyUUID(), nil
				},
				emptyUUID,
			)

			NewUUID := expr.Function(
				"NewUUID",
				func(params ...any) (any, error) {
					return newUUID(), nil
				},
				newUUID,
			)

			NullString := expr.Function(
				"NullString",
				func(params ...any) (any, error) {
					return nullString(), nil
				},
				nullString,
			)

			StringFrom := expr.Function(
				"StringFrom",
				func(params ...any) (any, error) {
					if val, ok := params[0].(string); !ok {
						return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - computation error - incorrect argument type, recieved '%s', expected '%s'", ex.entity.Name, baseFieldName, ex.Name, reflect.ValueOf(params[0]).Type().String(), reflect.TypeOf((*string)(nil)).Elem().String())).PrintfError()
					} else {
						return null.StringFrom(val), nil
					}
				},
				null.StringFrom,
			)

			NullFloat := expr.Function(
				"NullFloat",
				func(params ...any) (any, error) {
					return nullFloat(), nil
				},
				nullFloat,
			)

			FloatFrom := expr.Function(
				"FloatFrom",
				func(params ...any) (any, error) {
					if val, ok := params[0].(float64); !ok {
						return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - computation error - incorrect argument type, recieved '%s', expected '%s'", ex.entity.Name, baseFieldName, ex.Name, reflect.ValueOf(params[0]).Type().String(), reflect.TypeOf((*float64)(nil)).Elem().String())).PrintfError()
					} else {
						return null.FloatFrom(val), nil
					}
				},
				null.FloatFrom,
			)

			NullBool := expr.Function(
				"NullBool",
				func(params ...any) (any, error) {
					return nullBool(), nil
				},
				nullBool,
			)

			BoolFrom := expr.Function(
				"BoolFrom",
				func(params ...any) (any, error) {
					if val, ok := params[0].(bool); !ok {
						return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - computation error - incorrect argument type, recieved '%s', expected '%s'", ex.entity.Name, baseFieldName, ex.Name, reflect.ValueOf(params[0]).Type().String(), reflect.TypeOf((*bool)(nil)).Elem().String())).PrintfError()
					} else {
						return null.BoolFrom(val), nil
					}
				},
				null.BoolFrom,
			)

			NullInt := expr.Function(
				"NullInt",
				func(params ...any) (any, error) {
					return nullInt(), nil
				},
				nullInt,
			)

			IntFrom := expr.Function(
				"IntFrom",
				func(params ...any) (any, error) {
					if val, ok := params[0].(int64); !ok {
						return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - computation error - incorrect argument type, recieved '%s', expected '%s'", ex.entity.Name, baseFieldName, ex.Name, reflect.ValueOf(params[0]).Type().String(), reflect.TypeOf((*int64)(nil)).Elem().String())).PrintfError()
					} else {
						return null.IntFrom(val), nil
					}
				},
				null.IntFrom,
			)

			NullTime := expr.Function(
				"NullTime",
				func(params ...any) (any, error) {
					return nullTime(), nil
				},
				nullTime,
			)

			TimeFrom := expr.Function(
				"TimeFrom",
				func(params ...any) (any, error) {
					if val, ok := params[0].(time.Time); !ok {
						return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - computation error - incorrect argument type, recieved '%s', expected '%s'", ex.entity.Name, baseFieldName, ex.Name, reflect.ValueOf(params[0]).Type().String(), reflect.TypeOf((*time.Time)(nil)).Elem().String())).PrintfError()
					} else {
						return null.TimeFrom(val), nil
					}
				},
				null.TimeFrom,
			)

			options := []expr.Option{
				expr.AllowUndefinedVariables(), // Allow to use undefined variables https://pkg.go.dev/github.com/antonmedv/expr#AllowUndefinedVariables
				TimeNow,
				NullTimeNow,
				NewUUID,
				PtrEmptyUUID,
				EmptyUUID,
				PtrNewUUID,
				PtrUUID,
				NullString,
				StringFrom,
				NullFloat,
				FloatFrom,
				NullBool,
				BoolFrom,
				NullInt,
				IntFrom,
				NullTime,
				TimeFrom,
			}
			// TODO - вынести все глобальные опции отдельно

			if ex.program, err = expr.Compile(ex.Code, options...); err != nil {
				return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - compilation error", ex.entity.Name, baseFieldName, ex.Name)).PrintfError()
			}
		}

		if len(ex.FieldsName) > 0 {
			ex.fieldsMap = make(FieldsMap, len(ex.FieldsName))
			ex.fields = make(Fields, 0, len(ex.FieldsName))

			for _, fieldName := range ex.FieldsName {
				if exField := ex.entity.fieldByNameUnsafe(fieldName); exField != nil {

					if exField.Status != STATUS_ENABLED {
						return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - field '%s' must be enabled", ex.entity.Name, baseFieldName, ex.Name, fieldName))
					}

					if _, ok := ex.fieldsMap[exField.Name]; ok {
						return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s']  - duplicate field '%s'", ex.entity.Name, baseFieldName, ex.Name, fieldName))
					} else {
						ex.fieldsMap[exField.Name] = exField
					}

					ex.fields = append(ex.fields, exField)
					ex.fieldsString = ex.fieldsString + ", " + fieldName + "(" + exField.InternalType + ")"

				} else {
					return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - field '%s' not found", ex.entity.Name, baseFieldName, ex.Name, fieldName))
				}
				ex.fieldsString = strings.TrimLeft(ex.fieldsString, ", ")
			}
		}

		ex.isInit = true

		return nil
	}
	return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Expression '%s' - empty Entity or field", ex.Name))
}

func (ex *Expr) Run(externalId uint64, env interface{}) (interface{}, error) {
	if ex != nil && ex.entity != nil && ex.program != nil {

		if !ex.isInit {
			return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] was not init", ex.entity.Name, ex.field.Name, ex.Name))
		}

		//tic := time.Now()
		if output, err := expr.Run(ex.program, env); err != nil {
			return nil, _err.WithCauseTyped(_err.ERR_EXPR_COMMON_ERROR, externalId, err).PrintfInfo()
		} else {
			//_log.Info("SUCCESS: name, code, duration", ex.Name, ex.Code, time.Now().Sub(tic))
			return output, nil
		}
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil {}", []interface{}{ex}).PrintfError()
}

func (ex *Expr) Filter(externalId uint64, row *Object) (output interface{}, err error) {
	if ex != nil && ex.entity != nil && ex.program != nil && row != nil && row.ReflectValue.IsValid() {

		if !ex.isInit {
			return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Expression ['%s'] was not init", ex.entity.Name, ex.Name))
		}

		// На вход получаем только указатели на struct
		if row.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(row.ReflectValue).Kind() != reflect.Struct {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "row.Value must to be pointer to struct", []interface{}{row.ReflectValue.Kind().String(), reflect.Indirect(row.ReflectValue).Kind().String()}).PrintfError()
		}

		if ex.Type != EXPR_FILTER {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression ['%s'] - incorrect 'type' '%s'. Must be 'Filter'", ex.entity.Name, ex.Name, ex.Type))
		}

		env := make(map[string]interface{})

		_log.Info(fmt.Sprintf("Filter 1: \n'%+v', \n'%+v'", row.PtrValue, row.Value))

		// Сформируем набор значений полей для вычисления
		for _, exprField := range ex.fields {
			if exprFieldValue, err := row.FieldValue(exprField); err != nil {
				return nil, err
			} else {

				exprFieldValueIndirect := reflect.Indirect(exprFieldValue)
				_log.Info(fmt.Sprintf("Filter 2: \n'%+v', \n'%+v', \n'%+v', \n'%+v', \n'%+v'", exprFieldValue.Type(), exprFieldValueIndirect.Type(), exprFieldValue.Interface(), exprFieldValueIndirect.Interface(), reflect.Indirect(exprFieldValueIndirect).Interface()))

				if exprFieldValueIndirect.IsValid() && !exprFieldValueIndirect.IsZero() {
					rowsOutValue := reflect.Indirect(reflect.ValueOf(exprFieldValueIndirect.Interface()))
					if rowsOutValue.IsValid() && !rowsOutValue.IsZero() {

						_log.Info(fmt.Sprintf("Filter 3: \n'%+v', \n'%+v'", rowsOutValue.Type(), rowsOutValue.Interface()))

						env[exprField.GetTag("expr", true)] = rowsOutValue.Interface()
					}
					//for i := 0; i < rowsOutValue.Len(); i++ {
					//	rowInterface := rowsOutValue.Index(i).Interface()
					//	_log.Info(fmt.Sprintf("Filter 4: \n'%+v'", rowInterface))
					//
					//}
				}

				//if exprFieldValue.IsValid() && !exprFieldValue.IsZero() && exprFieldValueIndirect.IsValid() && !exprFieldValueIndirect.IsZero() {
				//	//_log.Info(fmt.Sprintf("Filter 3: \n'%+v', \n'%+v', \n'%+v'", exprFieldValue.Interface(), exprFieldValueIndirect.Interface(), reflect.Indirect(exprFieldValueIndirect).Interface()))
				//
				//	// В выражении может быть указано не имя поля, а его таг 'expr'
				//	env[exprField.GetTag("expr", true)] = reflect.Indirect(exprFieldValueIndirect).Interface()
				//	//env[exprField.GetTag("expr", true)] = exprFieldValue.Interface()
				//}
			}
		}

		// вызовем расчет
		if output, err = ex.Run(externalId, env); err != nil {
			return nil, err
		}

		_log.Info(fmt.Sprintf("Filter 4: \n'%+v', \n'%+v'", reflect.TypeOf(output), output))

		if output == nil {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression ['%s'] - empty filter result, fields ['%s'], values ['%s']", ex.entity.Name, ex.Name, strings.Join(ex.FieldsName, "','"), ArgsMapToStrings("','", env)))
		}

		//// Установим поле по результатам расчета
		//if err = ex.entity.SetFieldValue(ex.field, row, reflect.ValueOf(output)); err != nil {
		//	return nil, err
		//}

		return output, nil

	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil && row != nil && row.Value.IsValid() {}", []interface{}{ex, row}).PrintfError()
}

func (ex *Expr) CalculateField(externalId uint64, row *Object) (output interface{}, err error) {
	if ex != nil && ex.entity != nil && ex.program != nil && row != nil && row.ReflectValue.IsValid() {

		if !ex.isInit {
			return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] was not init", ex.entity.Name, ex.field.Name, ex.Name))
		}

		// На вход получаем только указатели на struct
		if row.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(row.ReflectValue).Kind() != reflect.Struct {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "row.Value must to be pointer to struct", []interface{}{row.ReflectValue.Kind().String(), reflect.Indirect(row.ReflectValue).Kind().String()}).PrintfError()
		}

		if ex.field == nil {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression ['%s'] - empty field pointer", ex.entity.Name, ex.Name))
		}

		if ex.Type != EXPR_CALCULATE {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - incorrect 'type' '%s'. Must be 'Calculate'", ex.entity.Name, ex.field.Name, ex.Name, ex.Type))
		}

		env := make(map[string]interface{})

		// Сформируем набор значений полей для вычисления
		for _, exprField := range ex.fields {
			if exprFieldValue, err := row.FieldValue(exprField); err != nil {
				return nil, err
			} else {
				// В выражении может быть указано не имя поля, а его таг 'expr'
				env[exprField.GetTag("expr", true)] = exprFieldValue.Interface()
			}
		}

		// вызовем расчет
		if output, err = ex.Run(externalId, env); err != nil {
			return nil, err
		}

		if output == nil {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - empty calculation result, fields ['%s'], values ['%s']", ex.entity.Name, ex.field.Name, ex.Name, strings.Join(ex.FieldsName, "','"), ArgsMapToStrings("','", env)))
		}

		// Установим поле по результатам расчета
		if err = ex.entity.SetFieldValue(ex.field, row, reflect.ValueOf(output)); err != nil {
			return nil, err
		}

		return output, nil

	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil && row != nil && row.Value.IsValid() {}", []interface{}{ex, row}).PrintfError()
}

func (ex *Expr) CopyField(externalId uint64, rowIn *Object, rowOut *Object) (output interface{}, err error) {
	if ex != nil && ex.entity != nil && ex.program != nil && rowIn != nil && rowIn.ReflectValue.IsValid() && rowOut != nil && rowOut.ReflectValue.IsValid() {

		// На вход получаем только указатели на struct
		if rowIn.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(rowIn.ReflectValue).Kind() != reflect.Struct {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "rowIn.Value must to be pointer to struct", []interface{}{rowIn.ReflectValue.Kind().String(), reflect.Indirect(rowIn.ReflectValue).Kind().String()}).PrintfError()
		}

		// На вход получаем только указатели на struct
		if rowOut.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(rowOut.ReflectValue).Kind() != reflect.Struct {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "rowOut.Value must to be pointer to struct", []interface{}{rowOut.ReflectValue.Kind().String(), reflect.Indirect(rowOut.ReflectValue).Kind().String()}).PrintfError()
		}

		if ex.field == nil {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression ['%s'] - empty field pointer", ex.entity.Name, ex.Name))
		}

		if ex.Type != EXPR_COPY {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - incorrect 'type' '%s'. Must be 'CopyField'", ex.entity.Name, ex.field.Name, ex.Name, ex.Type))
		}

		env := make(map[string]interface{})

		// Сформируем набор значений полей для вычисления из исходной структуры
		for _, exprField := range ex.fields {
			if exprFieldValue, err := rowIn.FieldValue(exprField); err != nil {
				return nil, err
			} else {
				// В выражении может быть указано не имя поля, а его таг 'expr'
				env[exprField.GetTag("expr", true)] = exprFieldValue.Interface()
			}
		}

		// вызовем расчет
		if output, err = ex.Run(externalId, env); err != nil {
			return nil, err
		}

		// Установим поле по результатам расчета
		if err = ex.entity.SetFieldValue(ex.field, rowOut, reflect.Indirect(reflect.ValueOf(output))); err != nil {
			return nil, err
		}

		return output, nil

	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil && rowIn != nil && rowIn.Value.IsValid() && && rowOut != nil && rowOut.Value.IsValid() {}", []interface{}{ex, rowIn, rowOut}).PrintfError()
}

func (ex *Expr) Convert(externalId uint64, rowIn *Object, rowOut *Object) (output interface{}, err error) {
	if ex != nil && ex.entity != nil && ex.program != nil && rowIn != nil && rowIn.ReflectValue.IsValid() && rowOut != nil && rowOut.ReflectValue.IsValid() {

		// На вход получаем только указатели на struct
		if rowIn.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(rowIn.ReflectValue).Kind() != reflect.Struct {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "rowIn.Value must to be pointer to struct", []interface{}{rowIn.ReflectValue.Kind().String(), reflect.Indirect(rowIn.ReflectValue).Kind().String()}).PrintfError()
		}

		// На вход получаем только указатели на struct
		if rowOut.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(rowOut.ReflectValue).Kind() != reflect.Struct {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "rowOut.Value must to be pointer to struct", []interface{}{rowOut.ReflectValue.Kind().String(), reflect.Indirect(rowOut.ReflectValue).Kind().String()}).PrintfError()
		}

		if ex.field == nil {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression ['%s'] - empty field pointer", ex.entity.Name, ex.Name))
		}

		if ex.Type != EXPR_CONVERT {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - incorrect 'type' '%s'. Must be 'Convert'", ex.entity.Name, ex.field.Name, ex.Name, ex.Type))
		}

		env := make(map[string]interface{})

		// Сформируем набор значений полей для вычисления из исходной структуры
		for _, exprField := range ex.fields {
			if exprFieldValue, err := rowIn.FieldValue(exprField); err != nil {
				return nil, err
			} else {
				// В выражении может быть указано не имя поля, а его таг 'expr'
				env[exprField.GetTag("expr", true)] = exprFieldValue.Interface()
			}
		}

		// вызовем расчет
		if output, err = ex.Run(externalId, env); err != nil {
			return nil, err
		}

		// Установим поле по результатам расчета
		if err = ex.entity.SetFieldValue(ex.field, rowOut, reflect.Indirect(reflect.ValueOf(output))); err != nil {
			return nil, err
		}

		return output, nil

	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil && rowIn != nil && rowIn.Value.IsValid() && && rowOut != nil && rowOut.Value.IsValid() {}", []interface{}{ex, rowIn, rowOut}).PrintfError()
}

//func (ex *Expr) CalculatePtr(externalId uint64, structPtrOutValue reflect.Value) (output interface{}, err error) {
//	if ex != nil && ex.entity != nil && ex.program != nil && structPtrOutValue.IsValid() {
//
//		// На вход получаем только указатели на struct
//		if structPtrOutValue.Kind() != reflect.Ptr || reflect.Indirect(structPtrOutValue).Kind() != reflect.Struct {
//			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "structPtrOutValue must to be pointer to struct", []interface{}{structPtrOutValue.Kind().String(), reflect.Indirect(structPtrOutValue).Kind().String()}).PrintfError()
//		}
//
//		if ex.field == nil {
//			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression ['%s'] - empty field pointer", ex.entity.Name, ex.Name))
//		}
//
//		if ex.Type != EXPR_CALCULATE {
//			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - incorrect 'type' '%s'. Must be 'CalculateField'", ex.entity.Name, ex.field.Name, ex.Name, ex.Type))
//		}
//
//		env := make(map[string]interface{})
//
//		// Сформируем набор значений полей для вычисления
//		for _, exprField := range ex.fields {
//			if exprFieldValue, err := ex.entity.FieldValuePtr(exprField, structPtrOutValue); err != nil {
//				return nil, err
//			} else {
//				// В выражении может быть указано не имя поля, а его таг 'expr'
//				env[exprField.GetTag("expr", true)] = exprFieldValue.Interface()
//			}
//		}
//
//		// вызовем расчет
//		if output, err = ex.Run(externalId, env); err != nil {
//			return nil, err
//		}
//
//		// Установим поле по результатам расчета
//		if err = ex.entity.SetFieldValuePtr(ex.field, structPtrOutValue, reflect.Indirect(reflect.ValueOf(output))); err != nil {
//			return nil, err
//		}
//
//		return output, nil
//
//	}
//	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil && structPtrOutValue.IsValid() {}", []interface{}{ex}).PrintfError()
//}
//
//func (ex *Expr) CopyPtr(externalId uint64, structPtrInValue reflect.Value, structPtrOutValue reflect.Value) (output interface{}, err error) {
//	if ex != nil && ex.entity != nil && ex.program != nil && structPtrInValue.IsValid() && structPtrOutValue.IsValid() {
//
//		// На вход получаем только указатели на struct
//		if structPtrOutValue.Kind() != reflect.Ptr || reflect.Indirect(structPtrOutValue).Kind() != reflect.Struct {
//			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "structPtrOutValue must to be pointer to struct", []interface{}{structPtrOutValue.Kind().String(), reflect.Indirect(structPtrOutValue).Kind().String()}).PrintfError()
//		}
//
//		// На вход получаем только указатели на struct
//		if structPtrInValue.Kind() != reflect.Ptr || reflect.Indirect(structPtrOutValue).Kind() != reflect.Struct {
//			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "structPtrOutValue must to be pointer to struct", []interface{}{structPtrOutValue.Kind().String(), reflect.Indirect(structPtrOutValue).Kind().String()}).PrintfError()
//		}
//
//		if ex.field == nil {
//			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression ['%s'] - empty field pointer", ex.entity.Name, ex.Name))
//		}
//
//		if ex.Type != EXPR_COPY {
//			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - incorrect 'type' '%s'. Must be 'CopyField'", ex.entity.Name, ex.field.Name, ex.Name, ex.Type))
//		}
//
//		env := make(map[string]interface{})
//
//		// Сформируем набор значений полей для вычисления
//		for _, exprField := range ex.fields {
//			if exprFieldValue, err := ex.entity.FieldValuePtr(exprField, structPtrInValue); err != nil {
//				return nil, err
//			} else {
//				// В выражении может быть указано не имя поля, а его таг 'expr'
//				env[exprField.GetTag("expr", true)] = exprFieldValue.Interface()
//			}
//		}
//
//		// вызовем расчет
//		if output, err = ex.Run(externalId, env); err != nil {
//			return nil, err
//		}
//
//		// Установим поле по результатам расчета
//		if err = ex.entity.SetFieldValuePtr(ex.field, structPtrOutValue, reflect.Indirect(reflect.ValueOf(output))); err != nil {
//			return nil, err
//		}
//
//		return output, nil
//
//	}
//	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil && structPtrInValue.IsValid() && structPtrOutValue.IsValid() {}", []interface{}{ex}).PrintfError()
//}
