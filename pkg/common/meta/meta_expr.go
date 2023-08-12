package meta

import (
	"fmt"
	"github.com/antonmedv/expr"
	"github.com/antonmedv/expr/vm"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	"reflect"
	"strings"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_recover "github.com/romapres2010/meta_api/pkg/common/recover"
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

func (ex *Expr) CheckAction(action ExprAction) bool {
	if ex != nil && ex.entity != nil {

		if ex.Status != STATUS_ENABLED {
			return false
		}

		// Только выражения, которые применимы к типу запроса
		if action == EXPR_ACTION_GET {
			if !(ex.Action == EXPR_ACTION_ALL || ex.Action == EXPR_ACTION_GET || ex.Action == EXPR_ACTION_INSIDE_GET || ex.Action == EXPR_ACTION_POST_GET) {
				return false
			} else {
				return true
			}
		} else if action == EXPR_ACTION_PUT {
			if !(ex.Action == EXPR_ACTION_ALL || ex.Action == EXPR_ACTION_PUT || ex.Action == EXPR_ACTION_PRE_PUT || ex.Action == EXPR_ACTION_POST_PUT) {
				return false
			} else {
				return true
			}
		} else if action == EXPR_ACTION_INSIDE_GET {
			if !(ex.Action == EXPR_ACTION_ALL || ex.Action == EXPR_ACTION_INSIDE_GET) {
				return false
			} else {
				return true
			}
		} else if action == EXPR_ACTION_POST_GET {
			if !(ex.Action == EXPR_ACTION_ALL || ex.Action == EXPR_ACTION_POST_GET) {
				return false
			} else {
				return true
			}
		} else if action == EXPR_ACTION_PRE_PUT {
			if !(ex.Action == EXPR_ACTION_ALL || ex.Action == EXPR_ACTION_PRE_PUT) {
				return false
			} else {
				return true
			}
		} else if action == EXPR_ACTION_POST_PUT {
			if !(ex.Action == EXPR_ACTION_ALL || ex.Action == EXPR_ACTION_POST_PUT) {
				return false
			} else {
				return true
			}
		} else {
			_err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' - incorrect action type. Allowed only 'PUT', 'GET', 'INSIDE_GET', 'POST_GET'", ex.entity.Name)).PrintfError()
			return false
		}
	}
	return false
}

func (ex *Expr) Run(externalId uint64, env interface{}) (interface{}, error) {
	if ex != nil && ex.entity != nil && ex.program != nil {

		if !ex.isInit {
			return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Expression '%s' Code=['%s'] - is not init", ex.entity.Name, ex.Name, ex.Code))
		}

		//tic := time.Now()
		if output, err := expr.Run(ex.program, env); err != nil {
			return nil, _err.WithCauseTyped(_err.ERR_ERROR, externalId, err, fmt.Sprintf("Entity '%s' Expression '%s' Code=['%s'] - error", ex.entity.Name, ex.Name, ex.Code)).PrintfError()
		} else {
			//_log.Info("SUCCESS: name, code, duration", ex.Name, ex.Code, time.Now().Sub(tic))
			return output, nil
		}
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil {}", []interface{}{ex}).PrintfError()
}

func (ex *Expr) FilterSliceFromStructField(externalId uint64, row *Object) (output interface{}, err error) {
	if ex != nil && ex.entity != nil && ex.program != nil && row != nil && row.RV.IsValid() {

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, externalId, "Filter", fmt.Sprintf("Entity '%s' Expression '%s' Code=['%s'] - recover from panic", ex.entity.Name, ex.Name, ex.Code))
			}
		}()

		if !ex.isInit {
			return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Expression '%s' Code=['%s'] - is not init", ex.entity.Name, ex.Name, ex.Code)).PrintfError()
		}

		// На вход получаем только указатели на struct
		if row.RV.Kind() != reflect.Ptr || reflect.Indirect(row.RV).Kind() != reflect.Struct {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "row.Value must to be pointer to struct", []interface{}{row.RV.Kind().String(), reflect.Indirect(row.RV).Kind().String()}).PrintfError()
		}

		if ex.Type != EXPR_FILTER {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression '%s' Code=['%s'] - incorrect 'type' '%s'. Must be '%s'", ex.entity.Name, ex.Name, ex.Code, ex.Type, EXPR_FILTER))
		}

		env := make(map[string]interface{})

		// Сформируем набор значений полей для вычисления
		for _, exprField := range ex.fields {
			if exprFieldRV, err := row.FieldRV(exprField); err != nil {
				return nil, err
			} else {

				if exprFieldRV.IsValid() && !exprFieldRV.IsZero() {

					exprFieldValueIndirect := reflect.Indirect(exprFieldRV) // interface{}

					if exprFieldValueIndirect.IsValid() && !exprFieldValueIndirect.IsZero() {
						exprSliceRV := reflect.Indirect(reflect.ValueOf(exprFieldValueIndirect.Interface())) // []struct

						if exprSliceRV.Kind() != reflect.Slice {
							return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression '%s' Code=['%s'] - incorrect field '%s' type '%s'. Must be 'Slice'", ex.entity.Name, ex.Name, ex.Code, exprSliceRV.Kind().String(), exprField.Name)).PrintfError()
						}

						if exprSliceRV.IsValid() && !exprSliceRV.IsZero() {
							env[exprField.GetTag("expr", true)] = exprSliceRV.Interface() // []struct
						}
					}
				}
			}
		}

		if len(env) > 0 { // на пустом массиве запускать нельзя

			// вызовем расчет
			if output, err = ex.Run(externalId, env); err != nil {
				return nil, err
			}

			// Пустой output - допустимая ситуация для фильтрации
			return output, nil
		}

		return nil, nil
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil && row != nil && row.Value.IsValid() {}", []interface{}{ex, row}).PrintfError()
}

func (ex *Expr) FilterSlice(externalId uint64, rows *Object) (output interface{}, err error) {
	if ex != nil && ex.entity != nil && ex.program != nil && rows != nil && rows.RV.IsValid() {

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, externalId, "Filter", fmt.Sprintf("Entity '%s' Expression '%s' Code=['%s'] - recover from panic", ex.entity.Name, ex.Name, ex.Code))
			}
		}()

		if !ex.isInit {
			return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Expression '%s' Code=['%s'] - is not init", ex.entity.Name, ex.Name, ex.Code)).PrintfError()
		}

		if !rows.IsSlice {
			return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' Expression '%s' Code=['%s'] - can be aplicabe only to slice object", ex.entity.Name, ex.Name, ex.Code)).PrintfError()
		}

		// На вход получаем только указатели на Slice
		if rows.RV.Kind() != reflect.Ptr || reflect.Indirect(rows.RV).Kind() != reflect.Slice {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "rows.Value must to be pointer to slice", []interface{}{rows.RV.Kind().String(), reflect.Indirect(rows.RV).Kind().String()}).PrintfError()
		}

		if ex.Type != EXPR_FILTER {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression '%s 'Code=['%s'] - incorrect 'type' '%s'. Must be '%s'", ex.entity.Name, ex.Name, ex.Code, ex.Type, EXPR_FILTER)).PrintfError()
		}

		env := make(map[string]interface{})

		// rows.Value содержит *[]interface{}
		if rows.Value != nil {
			rowsRV := reflect.Indirect(reflect.ValueOf(rows.Value))

			if rowsRV.IsValid() && !rowsRV.IsZero() {
				// Имя элемента фиксированное = Entity.Name
				env[rows.Entity.Name] = rowsRV.Interface() // []struct
			}
		}

		if len(env) > 0 { // на пустом массиве запускать нельзя

			// вызовем расчет
			if output, err = ex.Run(externalId, env); err != nil {
				return nil, err
			}

			// Пустой output - допустимая ситуация для фильтрации
			return output, nil
		}

		return nil, nil
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil && rows != nil && rows.Value.IsValid() {}", []interface{}{ex, rows}).PrintfError()
}

func (ex *Expr) CalculateField(externalId uint64, row *Object) (output interface{}, err error) {
	if ex != nil && ex.entity != nil && ex.program != nil && row != nil && row.RV.IsValid() {

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, externalId, "CalculateField", fmt.Sprintf("Entity '%s' Expression '%s' Code=['%s'] - recover from panic", ex.entity.Name, ex.Name, ex.Code))
			}
		}()

		if !ex.isInit {
			return nil, _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Entity '%s' field '%s' Expression '%s' Code=['%s'] is not init", ex.entity.Name, ex.field.Name, ex.Name, ex.Code)).PrintfError()
		}

		// На вход получаем только указатели на struct
		if row.RV.Kind() != reflect.Ptr || reflect.Indirect(row.RV).Kind() != reflect.Struct {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "row.Value must to be pointer to struct", []interface{}{row.RV.Kind().String(), reflect.Indirect(row.RV).Kind().String()}).PrintfError()
		}

		if ex.field == nil {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression '%s' Code=['%s'] - empty field pointer", ex.entity.Name, ex.Name, ex.Code)).PrintfError()
		}

		if ex.Type != EXPR_CALCULATE {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression '%s' Code=['%s'] - incorrect 'type' '%s'. Must be '%s'", ex.entity.Name, ex.field.Name, ex.Name, ex.Code, ex.Type, EXPR_CALCULATE))
		}

		env := make(map[string]interface{})

		// Сформируем набор значений полей для вычисления
		for _, exprField := range ex.fields {
			if exprFieldRV, err := row.FieldRV(exprField); err != nil {
				return nil, err
			} else {
				_log.Info(fmt.Sprintf("ex.Name='%s', 1 - exprFieldRV.String()='%s'", ex.Name, exprFieldRV.String()))

				//if exprField.InternalType == FIELD_TYPE_ASSOCIATION {
				//	// Извлечем из interface{} *struct{}
				//	exprFieldRV = reflect.Indirect(exprFieldRV) // *interface{} -> interface{}
				//	//_log.Info(fmt.Sprintf("ex.Name='%s', 2 - exprFieldRV.String()='%s'", ex.Name, exprFieldRV.String()))
				//
				//	//if exprFieldRV.IsValid() {
				//	//	exprFieldRV = reflect.ValueOf(exprFieldRV.Interface()) // *struct{}
				//	//	_log.Info(fmt.Sprintf("ex.Name='%s', 3 - exprFieldRV.String()='%s'", ex.Name, exprFieldRV.String()))
				//	//
				//	//	//exprFieldRV = reflect.Indirect(exprFieldRV) // struct
				//	//	//_log.Info(fmt.Sprintf("ex.Name='%s', 4 - exprFieldRV.String()='%s'/n", ex.Name, exprFieldRV.String()))
				//	//	//
				//	//	//if exprFieldRV.IsValid() {
				//	//	//	exprFieldRV = reflect.ValueOf(exprFieldRV.Interface()) // *struct{}
				//	//	//	_log.Info(fmt.Sprintf("ex.Name='%s', 5 - exprFieldRV.String()='%s'", ex.Name, exprFieldRV.String()))
				//	//	//
				//	//	//	exprFieldRV = reflect.Indirect(exprFieldRV) // struct
				//	//	//	_log.Info(fmt.Sprintf("ex.Name='%s', 6 - exprFieldRV.String()='%s'/n", ex.Name, exprFieldRV.String()))
				//	//	//}
				//	//}
				//}

				if exprFieldRV.IsValid() {
					env[exprField.GetTag("expr", true)] = exprFieldRV.Interface()
				}

				// В выражении может быть указано не имя поля, а его таг 'expr'
				//env[exprField.GetTag("expr", true)] = reflect.Indirect(exprFieldRV).Interface()
				//env[exprField.GetTag("expr", true)] = exprFieldRV.Interface()
			}
		}

		// вызовем расчет
		if output, err = ex.Run(externalId, env); err != nil {
			return nil, err
		}
		_log.Info(fmt.Sprintf("output='%v'", output))

		// TODO пустое вычисление может быть нормальной ситуацией
		if output == nil {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression '%s' Code=['%s'] - empty calculation result, fields ['%s'], values ['%s']", ex.entity.Name, ex.field.Name, ex.Name, ex.Code, strings.Join(ex.FieldsName, "','"), ArgsMapToStrings("','", env)))
		}

		// Установим поле по результатам расчета
		if err = row.SetFieldValue(ex.field, reflect.ValueOf(output)); err != nil {
			return nil, err
		}

		return output, nil

	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil && row != nil && row.Value.IsValid() {}", []interface{}{ex, row}).PrintfError()
}

func (ex *Expr) CopyField(externalId uint64, rowIn *Object, rowOut *Object) (output interface{}, err error) {
	if ex != nil && ex.entity != nil && ex.program != nil && rowIn != nil && rowIn.RV.IsValid() && rowOut != nil && rowOut.RV.IsValid() {

		// Функция восстановления после паники в reflect
		defer func() {
			r := recover()
			if r != nil {
				err = _recover.GetRecoverError(r, externalId, "CopyField", fmt.Sprintf("Entity '%s' Expression '%s' Code=['%s'] - recover from panic", ex.entity.Name, ex.Name, ex.Code))
			}
		}()

		// На вход получаем только указатели на struct
		if rowIn.RV.Kind() != reflect.Ptr || reflect.Indirect(rowIn.RV).Kind() != reflect.Struct {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "rowIn.Value must to be pointer to struct", []interface{}{rowIn.RV.Kind().String(), reflect.Indirect(rowIn.RV).Kind().String()}).PrintfError()
		}

		// На вход получаем только указатели на struct
		if rowOut.RV.Kind() != reflect.Ptr || reflect.Indirect(rowOut.RV).Kind() != reflect.Struct {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "rowOut.Value must to be pointer to struct", []interface{}{rowOut.RV.Kind().String(), reflect.Indirect(rowOut.RV).Kind().String()}).PrintfError()
		}

		if ex.field == nil {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression '%s' Code=['%s'] - empty field pointer", ex.entity.Name, ex.Name, ex.Code)).PrintfError()
		}

		if ex.Type != EXPR_COPY {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression '%s' Code=['%s'] - incorrect 'type' '%s'. Must be '%s'", ex.entity.Name, ex.field.Name, ex.Code, ex.Name, ex.Type, EXPR_COPY))
		}

		env := make(map[string]interface{})

		// Сформируем набор значений полей для вычисления из исходной структуры
		for _, exprField := range ex.fields {
			if exprFieldRV, err := rowIn.FieldRV(exprField); err != nil {
				return nil, err
			} else {
				// В выражении может быть указано не имя поля, а его таг 'expr'
				env[exprField.GetTag("expr", true)] = exprFieldRV.Interface()
			}
		}

		// вызовем расчет
		if output, err = ex.Run(externalId, env); err != nil {
			return nil, err
		}

		// Установим поле по результатам расчета
		if err = rowOut.SetFieldValue(ex.field, reflect.Indirect(reflect.ValueOf(output))); err != nil {
			return nil, err
		}

		return output, nil

	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "if ex != nil && ex.Entity != nil && ex.program != nil && rowIn != nil && rowIn.Value.IsValid() && && rowOut != nil && rowOut.Value.IsValid() {}", []interface{}{ex, rowIn, rowOut}).PrintfError()
}

func (ex *Expr) Convert(externalId uint64, rowIn *Object, rowOut *Object) (output interface{}, err error) {
	if ex != nil && ex.entity != nil && ex.program != nil && rowIn != nil && rowIn.RV.IsValid() && rowOut != nil && rowOut.RV.IsValid() {

		// На вход получаем только указатели на struct
		if rowIn.RV.Kind() != reflect.Ptr || reflect.Indirect(rowIn.RV).Kind() != reflect.Struct {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "rowIn.Value must to be pointer to struct", []interface{}{rowIn.RV.Kind().String(), reflect.Indirect(rowIn.RV).Kind().String()}).PrintfError()
		}

		// На вход получаем только указатели на struct
		if rowOut.RV.Kind() != reflect.Ptr || reflect.Indirect(rowOut.RV).Kind() != reflect.Struct {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, externalId, "rowOut.Value must to be pointer to struct", []interface{}{rowOut.RV.Kind().String(), reflect.Indirect(rowOut.RV).Kind().String()}).PrintfError()
		}

		if ex.field == nil {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression '%s' Code=['%s'] - empty field pointer", ex.entity.Name, ex.Name, ex.Code))
		}

		if ex.Type != EXPR_CONVERT {
			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression '%s' Code=['%s'] - incorrect 'type' '%s'. Must be 'Convert'", ex.entity.Name, ex.field.Name, ex.Code, ex.Name, ex.Type))
		}

		env := make(map[string]interface{})

		// Сформируем набор значений полей для вычисления из исходной структуры
		for _, exprField := range ex.fields {
			if exprFieldRV, err := rowIn.FieldRV(exprField); err != nil {
				return nil, err
			} else {
				// В выражении может быть указано не имя поля, а его таг 'expr'
				env[exprField.GetTag("expr", true)] = exprFieldRV.Interface()
			}
		}

		// вызовем расчет
		if output, err = ex.Run(externalId, env); err != nil {
			return nil, err
		}

		// Установим поле по результатам расчета
		if err = rowOut.SetFieldValue(ex.field, reflect.Indirect(reflect.ValueOf(output))); err != nil {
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
//			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression '%s' - empty field pointer", ex.entity.Name, ex.Name))
//		}
//
//		if ex.Type != EXPR_CALCULATE {
//			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression '%s' - incorrect 'type' '%s'. Must be 'CalculateField'", ex.entity.Name, ex.field.Name, ex.Name, ex.Type))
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
//			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' Expression '%s' - empty field pointer", ex.entity.Name, ex.Name))
//		}
//
//		if ex.Type != EXPR_COPY {
//			return nil, _err.NewTyped(_err.ERR_ERROR, externalId, fmt.Sprintf("Entity '%s' field '%s' Expression '%s' - incorrect 'type' '%s'. Must be 'CopyField'", ex.entity.Name, ex.field.Name, ex.Name, ex.Type))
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
