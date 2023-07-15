package storagedb

import (
    "context"
    "fmt"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _sql "github.com/romapres2010/meta_api/pkg/common/sqlxx"
)

// Config конфигурационные настройки
type Config struct {
    QueryOption QueryOptionConfig       `yaml:"query_option" json:"query_option"`
    DbMapCfg    map[string]*_sql.Config `yaml:"storage" json:"storage"`

    //DbSingleCfg *_sql.Config            `yaml:"db_single" json:"db_single"`
}

type QueryOptionConfig struct {
    NameFormat string `yaml:"name_format" json:"name_format"` // [name_format] формат именования полей в параметрах запроса 'json', 'yaml', 'xml', 'xsl', 'name'
    Delimiter  string `yaml:"delimiter" json:"delimiter"`     // [] разделить для определения спец параметров
    DbOrder    string `yaml:"db_order" json:"db_order"`       // [db_order] последовательность сортировки строк в ответе
    DbWhere    string `yaml:"db_where" json:"db_where"`       // [db_where] фраза where для встраивания в запрос
    DbLimit    string `yaml:"db_limit" json:"db_limit"`       // [db_limit] ограничение на выборку данных в запросе
    DbOffset   string `yaml:"db_offset" json:"db_offset"`     // [db_offset] сдвиг строки, с которой начать выводить данные в запросе
}

// Service represent CRUD service
type Service struct {
    ctx    context.Context    // корневой контекст при инициации сервиса
    cancel context.CancelFunc // функция закрытия глобального контекста
    cfg    *Config            // конфигурационные параметры
    errCh  chan<- error       // канал ошибок
    stopCh chan struct{}      // канал подтверждения об успешном закрытии сервиса

    //dbSingle *_sql.DB            // БД
    dbMap map[string]*_sql.DB // Набор БД для обработки. Сущности могут храниться в разных БД
}

// New create CRUD service
func New(ctx context.Context, errCh chan<- error, cfg *Config) (*Service, error) {
    //var err error
    _log.Info("Creating new CRUD service")

    { // входные проверки
        if cfg == nil {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if cfg == nil {}").PrintfError()
        }
    } // входные проверки

    // Создаем новый сервис
    service := &Service{
        cfg:    cfg,
        errCh:  errCh,
        stopCh: make(chan struct{}, 1), // канал подтверждения об успешном закрытии сервиса
    }

    // создаем контекст с отменой
    if ctx == nil {
        service.ctx, service.cancel = context.WithCancel(context.Background())
    } else {
        service.ctx, service.cancel = context.WithCancel(ctx)
    }

    //// Создадим подключение к БД
    //if cfg.DbSingleCfg != nil {
    //	if service.dbSingle, err = _sql.New(cfg.DbSingleCfg, nil); err != nil {
    //		return nil, err
    //	}
    //}

    if cfg.DbMapCfg != nil {
        service.dbMap = make(map[string]*_sql.DB, len(cfg.DbMapCfg))

        for dbName, dbConfig := range cfg.DbMapCfg {
            if db, err := _sql.New(dbConfig, nil); err != nil {
                return nil, err
            } else {
                service.dbMap[dbName] = db
            }
        }
    }

    _log.Info("CRUD service was created")
    return service, nil
}

func (s *Service) GetDb(dbName string) (*_sql.DB, error) {
    if s != nil {
        if db, ok := s.dbMap[dbName]; ok {
            return db, nil
        } else {
            return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("DB '%s' - does not registered", dbName)).PrintfError()
        }
    }
    return nil, nil
}

// Shutdown shutting down service
func (s *Service) Shutdown() (err error) {
    if s != nil {
        _log.Info("Shutdown CRUD service")

        defer s.cancel() // закрываем контекст

        //err = s.dbSingle.Close()
        //if err != nil {
        //	_err.WithCauseTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, err, "Error close dbSingle").PrintfError()
        //}

        // Закроем все остальные БД
        for dbName, db := range s.dbMap {
            err = db.Close()
            if err != nil {
                _err.WithCauseTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, err, "Error close db:"+dbName).PrintfError()
            }
        }

        _log.Info("CRUD service shutdown successfully")
        return nil
    }
    _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if s != nil {}", []interface{}{s}).PrintfError()
    return nil
}
