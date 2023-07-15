package message

import (
	"fmt"
	"strconv"
	"sync/atomic"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
)

const MESSAGE_CRITICAL = "CRITICAL"
const MESSAGE_ERROR = "ERROR"
const MESSAGE_INFO = "INFO"
const MESSAGE_WARNING = "WARNING"

var messageID uint64 // уникальный номер сообщения

// getNextMessageID - запросить номер следующего сообщения
func getNextMessageID() uint64 {
    return atomic.AddUint64(&messageID, 1)
}

// AppendTypedMessages - добавить сообщения в набор сообщений
func AppendTypedMessages(errorMessage map[string]Message) {
    for s, message := range errorMessage {
        globalTypedMessages[s] = message
    }
}

// Message Сообщение
//
//easyjson:json
type Message struct {
    Id                uint64       `json:"message_id" title:"message_id" cell:"1" sheet:"Message" xml:"id" yaml:"id"`
    ExternalId        uint64       `json:"response_id" title:"response_id" cell:"auto" xml:"external_id" yaml:"external_id"`
    Type              string       `json:"type" title:"type" cell:"auto" xml:"type" yaml:"type"`
    Code              string       `json:"code" title:"code" cell:"auto" xml:"code" yaml:"code"`
    Text              string       `json:"text" title:"text" cell:"auto" xml:"text" yaml:"text"`
    Trace             *string      `json:"trace,omitempty" title:"trace" cell:"auto" xml:"trace" yaml:"trace"`
    CauseError        error        `json:"cause_err,omitempty" title:"cause_err" cell:"auto" xml:"cause_err" yaml:"error"`
    CorrelateMessages MessageSlice `json:"correlate_messages,omitempty" title:"-" cell:"-" xml:"mess_cor" yaml:"mess_cor"`
}

// Error преобразовать сообщению к типу ошибка
func (mes *Message) Error(outTrace bool, depth int) *_err.Error {
    if mes != nil {
        var err *_err.Error

        if outTrace {
            err = _err.New(mes.Code, mes.Text)
            err.Caller = _log.GetCaller(depth)
        } else {
            err = _err.NewTraceEmpty(mes.Code, mes.Text)
        }

        err.ExternalId = mes.ExternalId
        err.CauseErr = mes.CauseError

        return err
    }
    return nil
}

// NewError Добавить сообщение
func (mes *Message) NewError(externalId uint64, args ...interface{}) *_err.Error {
    return _err.NewTyped(_err.ERR_COMMON_ERROR, externalId, fmt.Sprintf("Type:'%s', code:'%s', Text:'%s'", mes.Type, mes.Code, mes.Text))
}

// Format output
func (mes Message) Format(s fmt.State, verb rune) {
    switch verb {
    case 'v':
        _, _ = fmt.Fprintf(s, "[Type:'%s', Code:'%s', Text:'%s']", mes.Type, mes.Code, mes.Text)
    case 's':
        _, _ = fmt.Fprintf(s, "[Type:'%s', Code:'%s', Text:'%s']", mes.Type, mes.Code, mes.Text)
    case 'q':
        _, _ = fmt.Fprintf(s, "[Type:'%s', Code:'%s', Text:'%s']", mes.Type, mes.Code, mes.Text)
    }
}

// MessageSlice - набор сообщений
//
//easyjson:json
type MessageSlice []Message

// Errors преобразовать сообщению к типу ошибка
func (ms MessageSlice) Errors(outTrace bool, depth int) _err.Errors {
    if ms != nil {
        if len(ms) > 0 {
            errs := make(_err.Errors, 0, len(ms))
            for _, mes := range ms {
                err := mes.Error(outTrace, depth)
                errs = append(errs, err)
            }
            return errs
        }
    }
    return nil
}

// Error преобразовать сообщению к типу ошибка
func (ms MessageSlice) Error(messageText string, depth int) *_err.Error {
    if ms != nil {
        if len(ms) > 0 {
            err := _err.NewTyped(_err.ERR_ERROR, ms[0].ExternalId, messageText)
            err.Caller = _log.GetCaller(depth)
            for _, message := range ms {
                err.Details = append(err.Details, fmt.Sprintf("%v", message))
            }
            return err
        }
    }
    return nil
}

// ClearTrace очистить сообщения трассировки
func (ms MessageSlice) ClearTrace() {
    if ms != nil && len(ms) > 0 {
        for i := range ms {
            ms[i].Trace = nil
            if ms[i].CorrelateMessages != nil {
                ms[i].CorrelateMessages.ClearTrace()
            }
        }
    }
}

// Union объединить сообщения - убрать дубли
func (ms *MessageSlice) Union(ms2 MessageSlice) {
    if ms != nil {
        if ms2 != nil && len(ms2) > 0 {
            var mesMap = make(map[string]*Message, len(*ms)+len(ms2)) // максимальный размер равен сумме
            // добавим сообщения в map
            for i := range *ms {
                mesMap[((*ms)[i]).Text] = &(*ms)[i]
            }
            // объединим в общую, исключим дубли
            for i := range ms2 {
                mesMap[(ms2[i]).Text] = &ms2[i]
            }
            // Очистим текущий массив
            *ms = make([]Message, 0, len(mesMap))
            // Наполним
            for _, mes := range mesMap {
                *ms = append(*ms, *mes)
            }
        }
        return
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if ms != nil {}", []interface{}{ms}).PrintfError()
}

// Format output
func (ms MessageSlice) Format(s fmt.State, verb rune) {
    switch verb {
    case 'v', 's', 'q':
        if len(ms) > 0 {
            _, _ = fmt.Fprintln(s, "")
            _, _ = fmt.Fprintln(s, "<MESSAGES_BEGIN>")
            for i, mes := range ms {
                _, _ = fmt.Fprint(s, "MESSAGE: "+strconv.Itoa(i+1)+"("+strconv.Itoa(len(ms))+") - ")
                _, _ = fmt.Fprintln(s, mes)
            }
            _, _ = fmt.Fprintln(s, "<MESSAGES_END>")
        }
    }
}

// ToString output to plain string
func (ms MessageSlice) ToString() string {
    var str string
    for i, mes := range ms {
        str = str + fmt.Sprint(mes)
        if i < len(ms)-1 {
            str = str + ","
        }
    }

    return str
}

type Messages struct {
    // счетчики нужны для быстрой проверки на наличии ошибок и критичных ошибок
    ErrorCount         uint         `json:"error_count"`
    CriticalErrorCount uint         `json:"critical_error_count"`
    WarningCount       uint         `json:"warning_count"`
    InfoCount          uint         `json:"info_count"`
    M                  MessageSlice `json:"messages"`
    //MapOfErrors        map[string]*Message `json:"-"`
    //MapOfCritical      map[string]*Message `json:"-"`
    //MapOfWarnings      map[string]*Message `json:"-"`
}

func (mess *Messages) GetMessages() MessageSlice {
    if mess != nil {
        return mess.M
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return nil
}

func (mess *Messages) SetMessages(ms MessageSlice) {
    if mess != nil {
        mess.M = ms
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
}

func (mess *Messages) Union(mess2 *Messages) {
    if mess != nil && mess2 != nil {
        mess.M.Union(mess2.GetMessages())
        // TODO - при объединении может сократиться количество ошибок из-за дублей - пока не критично
        mess.ErrorCount += mess2.ErrorCount
        mess.CriticalErrorCount += mess2.CriticalErrorCount
        mess.WarningCount += mess2.WarningCount
        mess.InfoCount += mess2.InfoCount
        // TODO - при объединении может сократиться количество ошибок из-за дублей - пока не критично
        return
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil && mess2 != nil{}", []interface{}{mess}).PrintfError()
}

func (mess *Messages) HasOnlyWarning() bool {
    if mess != nil {
        return mess.ErrorCount == 0 && mess.CriticalErrorCount == 0 && mess.WarningCount != 0
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return false
}

func (mess *Messages) HasAnyError() bool {
    if mess != nil {
        return mess.ErrorCount > 0 || mess.CriticalErrorCount > 0
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return false
}

func (mess *Messages) HasError() bool {
    if mess != nil {
        return mess.ErrorCount > 0
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return false
}

func (mess *Messages) HasErrorCritical() bool {
    if mess != nil {
        return mess.CriticalErrorCount > 0
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return false
}

func (mess *Messages) Clear() {
    if mess != nil {
        mess.ErrorCount = 0
        mess.CriticalErrorCount = 0
        mess.WarningCount = 0
        mess.InfoCount = 0
        mess.M = make([]Message, 0)
        //mess.MapOfErrors = make(map[string]*Message)
        //mess.MapOfCritical = make(map[string]*Message)
        //mess.MapOfWarnings = make(map[string]*Message)
        return
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
}

func (mess *Messages) Empty() bool {
    if mess != nil {
        return len(mess.M) == 0
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return true
}

func (mess *Messages) Len() int {
    if mess != nil {
        return len(mess.M)
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return 0
}

func (mess *Messages) SetEmpty() *Messages {
    if mess != nil {
        mess.M = make([]Message, 0)
        //mess.MapOfErrors = make(map[string]*Message)
        //mess.MapOfCritical = make(map[string]*Message)
        //mess.MapOfWarnings = make(map[string]*Message)
        return mess
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return nil
}

func (mess *Messages) addByType(mes *Message) {
    if mess != nil && mes != nil {
        if mes.Type == MESSAGE_ERROR {
            mess.ErrorCount += 1
            //if mess.MapOfErrors == nil {
            //    mess.MapOfErrors = make(map[string]*Message)
            //}
            //mess.MapOfErrors[mes.Text] = mes
        } else if mes.Type == MESSAGE_CRITICAL {
            mess.CriticalErrorCount += 1
            //if mess.MapOfCritical == nil {
            //    mess.MapOfCritical = make(map[string]*Message)
            //}
            //mess.MapOfCritical[mes.Text] = mes
        } else if mes.Type == MESSAGE_WARNING {
            mess.WarningCount += 1
            //if mess.MapOfWarnings == nil {
            //    mess.MapOfWarnings = make(map[string]*Message)
            //}
            //mess.MapOfWarnings[mes.Text] = mes
        } else if mes.Type == MESSAGE_INFO {
            mess.InfoCount += 1
        }
        return
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "mess != nil && mes != nil", []interface{}{mess, mes}).PrintfError()
}

func New() Messages {
    var mess Messages
    mess.SetEmpty()
    return mess
}

// NewTypedMessage создать новое типизированное сообщение
func NewTypedMessage(externalId uint64, code string, args ...interface{}) Message {
    var mes Message

    if v, ok := globalTypedMessages[code]; ok {
        mes = v
        mes.Text = fmt.Sprintf(mes.Text, args...)
    } else {
        mes = globalTypedMessages[MES_MESSAGE_NOT_FOUND]
        mes.Text = fmt.Sprintf(mes.Text, code, _err.GetArgsString(args...))
    }

    // Извлечем trace из ошибки, если она первым параметром
    if len(args) > 0 {
        if myerr, ok := args[0].(*_err.Error); ok {
            trace := myerr.Trace
            mes.Trace = &trace
            //} else {
            //	trace := _err.GetTrace()
            //	mes.Trace = &trace
        }
        //} else {
        //	trace := _err.GetTrace()
        //	mes.Trace = &trace
    }

    mes.Id = getNextMessageID()
    mes.ExternalId = externalId

    return mes
}

// NewTypedMessageErr создать новое типизированное сообщение из связанной ошибки
func NewTypedMessageErr(externalId uint64, code string, err error, args ...interface{}) Message {
    mes := NewTypedMessage(externalId, code, args...)

    if err != nil {
        mes.CauseError = err
    }

    return mes
}

// AddTypedMessageCor Добавить типизированное сообщение и связь с коррелирующими сообщениями (делаем дубль cor сообщений)
func (mess *Messages) AddTypedMessageCor(messCor Messages, externalId uint64, code string, args ...interface{}) *Message {
    if mess != nil {
        mes := NewTypedMessage(externalId, code, args...)
        if len(messCor.GetMessages()) != 0 {
            mes.CorrelateMessages = messCor.GetMessages()
            mess.ErrorCount = messCor.ErrorCount
            mess.CriticalErrorCount = messCor.CriticalErrorCount
            mess.WarningCount = messCor.WarningCount
            mess.InfoCount = messCor.InfoCount
        }
        mess.M = append(mess.M, mes)
        mess.addByType(&mes)
        return &mes
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return nil
}

// AddTypedMessage Добавить типизированное сообщение
func (mess *Messages) AddTypedMessage(externalId uint64, code string, args ...interface{}) *Message {
    if mess != nil {
        mes := NewTypedMessage(externalId, code, args...)
        mess.M = append(mess.M, mes)
        mess.addByType(&mes)
        return &mes
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return nil
}

// AddTypedMessageErr Добавить типизированное сообщение
func (mess *Messages) AddTypedMessageErr(externalId uint64, code string, err error, args ...interface{}) *Message {
    if mess != nil {
        mes := NewTypedMessageErr(externalId, code, err, args...)
        mess.M = append(mess.M, mes)
        mess.addByType(&mes)
        return &mes
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return nil
}

// ClearTrace очистить сообщения трассировки
func (mess *Messages) ClearTrace() {
    if mess != nil {
        mess.M.ClearTrace()
        return
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
}

// NewErrorTypedMessage Добавить типизированное сообщение и вернуть ошибку
func (mess *Messages) NewErrorTypedMessage(externalId uint64, code string, args ...interface{}) *_err.Error {
    if mess != nil {
        return mess.AddTypedMessage(externalId, code, args...).NewError(externalId)
        //return mess.AddTypedMessage(externalId, code, args...).NewError(externalId).PrintfInfo(1)
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return nil
}

// NewErrorTypedMessageCor Добавить типизированное сообщение и вернуть ошибку
func (mess *Messages) NewErrorTypedMessageCor(messCor Messages, externalId uint64, code string, args ...interface{}) *_err.Error {
    if mess != nil {
        return mess.AddTypedMessageCor(messCor, externalId, code, args...).NewError(externalId)
        //return mess.AddTypedMessage(externalId, code, args...).NewError(externalId).PrintfInfo(1)
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return nil
}

// AppendMessages Добавить сообщение
func (mess *Messages) AppendMessages(messages Messages) {
    if mess != nil {
        if len(messages.M) > 0 {
            mess.M = append(mess.M, messages.M...) // добавим локальные ошибки в общий пул
            mess.ErrorCount += messages.ErrorCount
            mess.CriticalErrorCount += messages.CriticalErrorCount
            mess.WarningCount += messages.WarningCount
            mess.InfoCount += messages.InfoCount
        }
        return
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
}

// AppendMessageSlice Добавить сообщение
func (mess *Messages) AppendMessageSlice(mesSlice MessageSlice) {
    if mess != nil {
        if len(mesSlice) > 0 {
            mess.M = append(mess.M, mesSlice...) // добавим локальные ошибки в общий пул
            for _, m := range mesSlice {
                mess.addByType(&m)
            }
        }
        return
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
}

// AddMessage Добавить сообщение
func (mess *Messages) AddMessage(m *Message) *Message {
    if mess != nil {
        mess.M = append(mess.M, *m)
        mess.addByType(m)
        return m
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return nil
}

// NewErrorMessage Добавить сообщение и вернуть ошибку
func (mess *Messages) NewErrorMessage(externalId uint64, m *Message) *_err.Error {
    if mess != nil {
        return mess.AddMessage(m).NewError(externalId)
    }
    _ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if mess != nil {}", []interface{}{mess}).PrintfError()
    return nil
}

// ToString output to plain string
func (mess *Messages) ToString() string {
    return mess.GetMessages().ToString()
}

// Format output
func (mess Messages) Format(s fmt.State, verb rune) {
    switch verb {
    case 'v':
        _, _ = fmt.Fprint(s, mess.GetMessages())
    case 's':
        _, _ = fmt.Fprint(s, mess.GetMessages())
    case 'q':
        _, _ = fmt.Fprint(s, mess.GetMessages())
    }
}
