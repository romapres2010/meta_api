package meta

import (
    "fmt"
    "reflect"
    "strings"
    "time"

    "github.com/antonmedv/expr"
    "github.com/antonmedv/expr/vm"
    "github.com/google/uuid"
    _err "github.com/romapres2010/meta_api/pkg/common/error"
)

type ExprType string

const (
    EXPR_CALCULATE ExprType = "Calculate"
    EXPR_VALIDATE  ExprType = "Validate"
    EXPR_FILTER    ExprType = "Filter"
    EXPR_COPY      ExprType = "Copy"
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

// Expr - вычисляемое выражение
type Expr struct {
    Name       string     `yaml:"name,omitempty" json:"name,omitempty" xml:"name,omitempty"`       // Имя выражения
    Type       ExprType   `yaml:"type,omitempty" json:"type,omitempty" xml:"type,omitempty"`       // Тип выражения
    Action     ExprAction `yaml:"action,omitempty" json:"action,omitempty" xml:"action,omitempty"` // В каких условиях срабатывает выражение
    Code       string     `yaml:"code,omitempty" json:"code,omitempty" xml:"code,omitempty"`       // Текст выражения
    FieldsName []string   `yaml:"fields,omitempty" json:"fields,omitempty" xml:"fields,omitempty"` // Поля сущности, участвующие в выражении

    Fields       Fields    `yaml:"-" json:"-" xml:"-"` // Поля выражения, после разбора
    FieldsMap    FieldsMap `yaml:"-" json:"-" xml:"-"` // Поля выражения, после разбора для быстрого поиска
    FieldsString string    `yaml:"-" json:"-" xml:"-"` // Сформатированный список полей выражения
    Field        *Field    `yaml:"-" json:"-" xml:"-"` // Поле к которой относится выражение
    Entity       *Entity   `yaml:"-" json:"-" xml:"-"` // Сущность поля к которой относится выражение

    program *vm.Program // Скомпилированное выражение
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

func (ex *Expr) init() (err error) {
    if ex.Entity != nil {

        var baseFieldName string
        if ex.Field != nil {
            baseFieldName = ex.Field.Name // Выражение может быть привязано к сущности в целом
        }

        if ex.Type != EXPR_CALCULATE && ex.Type != EXPR_VALIDATE && ex.Type != EXPR_FILTER && ex.Type != EXPR_COPY {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - incorrect 'type' '%s'", ex.Entity.Name, baseFieldName, ex.Name, ex.Type))
        }

        if ex.Action != EXPR_ACTION_ALL && ex.Action != EXPR_ACTION_GET && ex.Action != EXPR_ACTION_POST_GET && ex.Action != EXPR_ACTION_INSIDE_GET && ex.Action != EXPR_ACTION_PUT && ex.Action != EXPR_ACTION_PRE_PUT && ex.Action != EXPR_ACTION_POST_PUT {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - incorrect 'action' '%s'", ex.Entity.Name, baseFieldName, ex.Name, ex.Action))
        }

        if ex.Code == "" {
            return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("field '%s' field '%s' Expression ['%s'] - code", ex.Entity.Name, baseFieldName, ex.Name))
        }

        if ex.Name == "" {
            ex.Name = ex.Code // В качестве имени используем собственно выражение
        }

        if ex.Code != "-" { // Не требуется настраивать компилятор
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
                        return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - computation error - incorrect argument type, recieved '%s', expected '%s'", ex.Entity.Name, baseFieldName, ex.Name, reflect.ValueOf(params[0]).Type().String(), reflect.TypeOf((*uuid.UUID)(nil)).String())).PrintfError()
                    } else {
                        return ptrUUID(val), nil
                    }
                },
                ptrUUID,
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
                        return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - computation error - incorrect argument type, recieved '%s', expected '%s'", ex.Entity.Name, baseFieldName, ex.Name, reflect.ValueOf(params[0]).Type().String(), reflect.TypeOf((*string)(nil)).Elem().String())).PrintfError()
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
                        return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - computation error - incorrect argument type, recieved '%s', expected '%s'", ex.Entity.Name, baseFieldName, ex.Name, reflect.ValueOf(params[0]).Type().String(), reflect.TypeOf((*float64)(nil)).Elem().String())).PrintfError()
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
                        return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - computation error - incorrect argument type, recieved '%s', expected '%s'", ex.Entity.Name, baseFieldName, ex.Name, reflect.ValueOf(params[0]).Type().String(), reflect.TypeOf((*bool)(nil)).Elem().String())).PrintfError()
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
                        return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - computation error - incorrect argument type, recieved '%s', expected '%s'", ex.Entity.Name, baseFieldName, ex.Name, reflect.ValueOf(params[0]).Type().String(), reflect.TypeOf((*int64)(nil)).Elem().String())).PrintfError()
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
                        return nil, _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - computation error - incorrect argument type, recieved '%s', expected '%s'", ex.Entity.Name, baseFieldName, ex.Name, reflect.ValueOf(params[0]).Type().String(), reflect.TypeOf((*time.Time)(nil)).Elem().String())).PrintfError()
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

            if ex.program, err = expr.Compile(ex.Code, options...); err != nil {
                return _err.WithCauseTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, err, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - compilation error", ex.Entity.Name, baseFieldName, ex.Name)).PrintfError()
            }
        }

        if len(ex.FieldsName) > 0 {
            ex.FieldsMap = make(FieldsMap, len(ex.FieldsName))
            ex.Fields = make(Fields, 0, len(ex.FieldsName))

            for _, fieldName := range ex.FieldsName {
                if field := ex.Entity.fieldByNameUnsafe(fieldName); field != nil {

                    if field.Status != STATUS_ENABLED {
                        return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - field '%s' must be enabled", ex.Entity.Name, baseFieldName, ex.Name, fieldName))
                    }

                    if _, ok := ex.FieldsMap[field.Name]; ok {
                        return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s']  - duplicate field '%s'", ex.Entity.Name, baseFieldName, ex.Name, fieldName))
                    } else {
                        ex.FieldsMap[field.Name] = field
                    }

                    ex.Fields = append(ex.Fields, field)
                    ex.FieldsString = ex.FieldsString + ", " + fieldName + "(" + field.InternalType + ")"

                } else {
                    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - field '%s' not found", ex.Entity.Name, baseFieldName, ex.Name, fieldName))
                }
                ex.FieldsString = strings.TrimLeft(ex.FieldsString, ", ")
            }
        }

        return nil
    }
    return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("expression - empty Entity or field"))
}

func (ex *Expr) Run(externalId uint64, env interface{}) (interface{}, error) {
    if ex != nil && ex.Entity != nil && ex.program != nil {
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

func (ex *Expr) Calculate(externalId uint64, row *Object) (output interface{}, err error) {
    if ex != nil && ex.Entity != nil && ex.program != nil && row != nil && row.ReflectValue.IsValid() {

        // На вход получаем только указатели на struct
        if row.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(row.ReflectValue).Kind() != reflect.Struct {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "row.Value must to be pointer to struct", []interface{}{row.ReflectValue.Kind().String(), reflect.Indirect(row.ReflectValue).Kind().String()}).PrintfError()
        }

        if ex.Field == nil {
            return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression ['%s'] - empty field pointer", ex.Entity.Name, ex.Name))
        }

        if ex.Type != EXPR_CALCULATE {
            return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - incorrect 'type' '%s'. Must be 'Calculate'", ex.Entity.Name, ex.Field.Name, ex.Name, ex.Type))
        }

        env := make(map[string]interface{})

        // Сформируем набор значений полей для вычисления
        for _, exprField := range ex.Fields {
            if exprFieldValue, err := ex.Entity.FieldValue(exprField, row); err != nil {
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
            return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - empty calculation result, fields ['%s'], values ['%s']", ex.Entity.Name, ex.Field.Name, ex.Name, strings.Join(ex.FieldsName, "','"), ArgsMapToStrings("','", env)))
        }

        // Установим поле по результатам расчета
        if err = ex.Entity.SetFieldValue(ex.Field, row, reflect.ValueOf(output)); err != nil {
            return nil, err
        }

        return output, nil

    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil && row != nil && row.Value.IsValid() {}", []interface{}{ex, row}).PrintfError()
}

func (ex *Expr) Copy(externalId uint64, rowIn *Object, rowOut *Object) (output interface{}, err error) {
    if ex != nil && ex.Entity != nil && ex.program != nil && rowIn != nil && rowIn.ReflectValue.IsValid() && rowOut != nil && rowOut.ReflectValue.IsValid() {

        // На вход получаем только указатели на struct
        if rowIn.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(rowIn.ReflectValue).Kind() != reflect.Struct {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "rowIn.Value must to be pointer to struct", []interface{}{rowIn.ReflectValue.Kind().String(), reflect.Indirect(rowIn.ReflectValue).Kind().String()}).PrintfError()
        }

        // На вход получаем только указатели на struct
        if rowOut.ReflectValue.Kind() != reflect.Ptr || reflect.Indirect(rowOut.ReflectValue).Kind() != reflect.Struct {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "rowOut.Value must to be pointer to struct", []interface{}{rowOut.ReflectValue.Kind().String(), reflect.Indirect(rowOut.ReflectValue).Kind().String()}).PrintfError()
        }

        if ex.Field == nil {
            return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression ['%s'] - empty field pointer", ex.Entity.Name, ex.Name))
        }

        if ex.Type != EXPR_COPY {
            return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - incorrect 'type' '%s'. Must be 'Copy'", ex.Entity.Name, ex.Field.Name, ex.Name, ex.Type))
        }

        env := make(map[string]interface{})

        // Сформируем набор значений полей для вычисления из исходной структуры
        for _, exprField := range ex.Fields {
            if exprFieldValue, err := ex.Entity.FieldValue(exprField, rowIn); err != nil {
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
        if err = ex.Entity.SetFieldValue(ex.Field, rowOut, reflect.Indirect(reflect.ValueOf(output))); err != nil {
            return nil, err
        }

        return output, nil

    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil && rowIn != nil && rowIn.Value.IsValid() && && rowOut != nil && rowOut.Value.IsValid() {}", []interface{}{ex, rowIn, rowOut}).PrintfError()
}

func (ex *Expr) CalculatePtr(externalId uint64, structPtrOutValue reflect.Value) (output interface{}, err error) {
    if ex != nil && ex.Entity != nil && ex.program != nil && structPtrOutValue.IsValid() {

        // На вход получаем только указатели на struct
        if structPtrOutValue.Kind() != reflect.Ptr || reflect.Indirect(structPtrOutValue).Kind() != reflect.Struct {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "structPtrOutValue must to be pointer to struct", []interface{}{structPtrOutValue.Kind().String(), reflect.Indirect(structPtrOutValue).Kind().String()}).PrintfError()
        }

        if ex.Field == nil {
            return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression ['%s'] - empty field pointer", ex.Entity.Name, ex.Name))
        }

        if ex.Type != EXPR_CALCULATE {
            return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - incorrect 'type' '%s'. Must be 'Calculate'", ex.Entity.Name, ex.Field.Name, ex.Name, ex.Type))
        }

        env := make(map[string]interface{})

        // Сформируем набор значений полей для вычисления
        for _, exprField := range ex.Fields {
            if exprFieldValue, err := ex.Entity.FieldValuePtr(exprField, structPtrOutValue); err != nil {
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
        if err = ex.Entity.SetFieldValuePtr(ex.Field, structPtrOutValue, reflect.Indirect(reflect.ValueOf(output))); err != nil {
            return nil, err
        }

        return output, nil

    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil && structPtrOutValue.IsValid() {}", []interface{}{ex}).PrintfError()
}

func (ex *Expr) CopyPtr(externalId uint64, structPtrInValue reflect.Value, structPtrOutValue reflect.Value) (output interface{}, err error) {
    if ex != nil && ex.Entity != nil && ex.program != nil && structPtrInValue.IsValid() && structPtrOutValue.IsValid() {

        // На вход получаем только указатели на struct
        if structPtrOutValue.Kind() != reflect.Ptr || reflect.Indirect(structPtrOutValue).Kind() != reflect.Struct {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "structPtrOutValue must to be pointer to struct", []interface{}{structPtrOutValue.Kind().String(), reflect.Indirect(structPtrOutValue).Kind().String()}).PrintfError()
        }

        // На вход получаем только указатели на struct
        if structPtrInValue.Kind() != reflect.Ptr || reflect.Indirect(structPtrOutValue).Kind() != reflect.Struct {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "structPtrOutValue must to be pointer to struct", []interface{}{structPtrOutValue.Kind().String(), reflect.Indirect(structPtrOutValue).Kind().String()}).PrintfError()
        }

        if ex.Field == nil {
            return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression ['%s'] - empty field pointer", ex.Entity.Name, ex.Name))
        }

        if ex.Type != EXPR_COPY {
            return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression ['%s'] - incorrect 'type' '%s'. Must be 'Copy'", ex.Entity.Name, ex.Field.Name, ex.Name, ex.Type))
        }

        env := make(map[string]interface{})

        // Сформируем набор значений полей для вычисления
        for _, exprField := range ex.Fields {
            if exprFieldValue, err := ex.Entity.FieldValuePtr(exprField, structPtrInValue); err != nil {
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
        if err = ex.Entity.SetFieldValuePtr(ex.Field, structPtrOutValue, reflect.Indirect(reflect.ValueOf(output))); err != nil {
            return nil, err
        }

        return output, nil

    }
    return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil && structPtrInValue.IsValid() && structPtrOutValue.IsValid() {}", []interface{}{ex}).PrintfError()
}
