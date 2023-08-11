package storagedb

import (
    "context"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _sql "github.com/romapres2010/meta_api/pkg/common/sqlxx"

    storage "github.com/romapres2010/meta_api/pkg/meta_api/storageservice"
)

// Config конфигурационные настройки
type Config struct {
    QueryOption QueryOptionConfig       `yaml:"query_option" json:"query_option"`
    DbMapCfg    map[string]*_sql.Config `yaml:"storages" json:"storage"`
}

type QueryOptionConfig struct {
    NameFormat     string `yaml:"name_format" json:"name_format"`         // [name_format] формат именования полей в параметрах запроса 'json', 'yaml', 'xml', 'xsl', 'name'
    DelimiterStart string `yaml:"delimiter_start" json:"delimiter_start"` // [ разделить начало для определения спец параметров
    DelimiterEnd   string `yaml:"delimiter_end" json:"delimiter_end"`     // ] разделить конец для определения спец параметров
    DbOrder        string `yaml:"db_order" json:"db_order"`               // [db_order] последовательность сортировки строк в ответе
    DbWhere        string `yaml:"db_where" json:"db_where"`               // [db_where] фраза where для встраивания в запрос
    DbLimit        string `yaml:"db_limit" json:"db_limit"`               // [db_limit] ограничение на выборку данных в запросе
    DbOffset       string `yaml:"db_offset" json:"db_offset"`             // [db_offset] сдвиг строки, с которой начать выводить данные в запросе
}

// Service represent DB API services
type Service struct {
    ctx    context.Context    // корневой контекст при инициации сервиса
    cancel context.CancelFunc // функция закрытия глобального контекста
    cfg    *Config            // конфигурационные параметры
    errCh  chan<- error       // канал ошибок
    stopCh chan struct{}      // канал подтверждения об успешном закрытии сервиса

    storageServiceMap map[string]storage.Service // Набор сервисов хранения для обработки
    storageMap        map[string]*Storage        // Сервисы внешнего хранения данных
}

// Storage represent DB API service
type Storage struct {
    db      *_sql.DB     // БД для обработки
    dbCfg   *_sql.Config // Конфиг БД для обработки
    service *Service     // родительский сервис
}

// New create API service
func New(ctx context.Context, errCh chan<- error, cfg *Config) (*Service, error) {
    _log.Info("Creating new API service")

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

    if cfg.DbMapCfg != nil {
        //service.dbMap = make(map[string]*_sql.DB, len(cfg.DbMapCfg))
        service.storageMap = make(map[string]*Storage, len(cfg.DbMapCfg))
        service.storageServiceMap = make(map[string]storage.Service, len(cfg.DbMapCfg))

        for dbName, dbConfig := range cfg.DbMapCfg {
            if db, err := _sql.New(dbConfig, nil); err != nil {
                return nil, err
            } else {
                //service.dbMap[dbName] = db
                strg := &Storage{
                    db:      db,
                    dbCfg:   dbConfig,
                    service: service,
                }
                service.storageMap[dbName] = strg
                service.storageServiceMap[dbName] = strg
            }
        }
    }

    _log.Info("DB API service was created")
    return service, nil
}

func (s *Service) StorageServiceMap() map[string]storage.Service {
    if s != nil {
        return s.storageServiceMap
    }
    return nil
}

// Shutdown shutting down service
func (s *Service) Shutdown() (err error) {
    if s != nil {
        _log.Info("Shutdown API service")

        defer s.cancel() // закрываем контекст

        // Закроем все БД
        for dbName, strg := range s.storageMap {
            err = strg.db.Close()
            if err != nil {
                _err.WithCauseTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, err, "Error close db:"+dbName).PrintfError()
            }
        }

        _log.Info("API service shutdown successfully")
        return nil
    }
    _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if s != nil {}", []interface{}{s}).PrintfError()
    return nil
}
