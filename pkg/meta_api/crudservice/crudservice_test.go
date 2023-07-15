package crudservice

import (
    "context"
    "os"
    "testing"
    "time"

    "gopkg.in/yaml.v3"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _metrics "github.com/romapres2010/meta_api/pkg/common/metrics"

    crudcacheservice "github.com/romapres2010/meta_api/pkg/meta_api/cacheristretto"
    cruddbservice "github.com/romapres2010/meta_api/pkg/meta_api/storagedb"
    storage "github.com/romapres2010/meta_api/pkg/meta_api/storageservice"

    //model "github.com/romapres2010/meta_api/pkg/utce_api/model"
)

const (
    ENV_UTCE_CONFIG_FILE = "UTCE_CONFIG_FILE"
    ENV_UTCE_LOG_LEVEL   = "UTCE_LOG_LEVEL"
    ENV_UTCE_LOG_FILE    = "UTCE_LOG_FILE"
)

// Config represent daemon options
type GlobalConfig struct {
    MemoryLimit     int64         `yaml:"memory_limit" json:"memory_limit"`         // рекомендуемый предел памяти в байтах - использовать для запуска в контейнере
    ConfigFile      string        `yaml:"config_file" json:"config_file"`           // основной файл конфигурации
    ShutdownTimeout time.Duration `yaml:"shutdown_timeout" json:"shutdown_timeout"` // максимальное время жестокой остановки daemon

    EnvConfigFile string `yaml:"env_config_file" json:"env_config_file"` // основной файл конфигурации
    EnvLogLevel   string `yaml:"env_log_level" json:"env_log_level"`     // уровень логирования из командной строки
    EnvLogFile    string `yaml:"env_log_file" json:"env_log_file"`       // расположение log файла

    // Конфигурация вложенных сервисов
    LoggerCfg           _log.Config              `yaml:"logger" json:"logger"`                   // конфигурация сервиса логирования
    CrudServiceCfg      *Config                  `yaml:"crud_service" json:"crud_service"`       // конфигурация CRUD сервиса
    CrudCacheServiceCfg *crudcacheservice.Config `yaml:"crud_cache" json:"crud_cache"`           // конфигурация CRUD Cache сервиса
    CrudDbServiceCfg    *cruddbservice.Config    `yaml:"crud_db_service" json:"crud_db_service"` // конфигурация CRUD сервиса БД
    MetricsCfg          _metrics.Config          `yaml:"metrics" json:"metrics"`                 // конфигурация сбора метрик
}

// LoadYamlConfig load configuration file
func (cfg *GlobalConfig) LoadYamlConfig(fileName string) error {
    if cfg != nil {
        var err error
        var fileInfo os.FileInfo
        var file *os.File

        cfg.ConfigFile = fileName

        if fileName == "" {
            return _err.NewTyped(_err.ERR_EMPTY_CONFIG_FILE, _err.ERR_UNDEFINED_ID).PrintfError()
        }
        _log.Info("Loading config from file: FileName", fileName)

        // Считать информацию о файле
        fileInfo, err = os.Stat(fileName)
        if os.IsNotExist(err) {
            return _err.NewTyped(_err.ERR_CONFIG_FILE_NOT_EXISTS, _err.ERR_UNDEFINED_ID, fileName).PrintfError()
        }

        _log.Info("Config file exist: FileName, FileInfo", fileName, fileInfo)

        { // Считать конфигурацию из файла
            file, err = os.Open(fileName)
            if err != nil {
                return err
            }
            defer func() {
                if file != nil {
                    err = file.Close()
                    if err != nil {
                        _ = _err.WithCauseTyped(_err.ERR_COMMON_ERROR, _err.ERR_UNDEFINED_ID, err, "config.LoadYamlConfig -> os.File.Close()").PrintfError()
                    }
                }
            }()

            decoder := yaml.NewDecoder(file)
            err = decoder.Decode(cfg)

            if err != nil {
                return _err.WithCauseTyped(_err.ERR_CONFIG_FILE_LOAD_ERROR, _err.ERR_UNDEFINED_ID, err, fileName).PrintfError()
            }
        } // Считать конфигурацию из файла
        return nil
    }
    return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if cfg != nil {}").PrintfError()
}

type CreateRowTestCase struct {
    EntityName   string
    QueryOptions storage.QueryOptions
    RowData      string
}

var CreateRowTestCase1 = CreateRowTestCase{
    EntityName: "Route",
    QueryOptions: storage.QueryOptions{
        "[fields]":             "ExternalId",
        "[skip_cache]":         "false",
        "[use_cache]":          "true",
        "[embed_error]":        "true",
        "[cascade_up]":         "",
        "[cascade_down]":       "",
        "[name_format]":        "name",
        "[out_format]":         "json",
        "[out_trace]":          "false",
        "[ignore_extra_field]": "true",
        "[db_order]":           "",
        "[validate]":           "true",
        "[multi_row]":          "false",
    },
    RowData: `
	{
		"external_id": "SDFF-GFSE-SFWR-SDFW",
		"segment_code": "default",
		"route_code": "AE RUW-AU MEL-198121111",
		"route_code_struct": "__11111111111111__",
		"route_name": "Ruwais FERT Melbourne FERT Yarraville 6 19812111",
		"from_date": "2000-01-01T00:00:00Z",
		"to_date": "2100-01-01T00:00:00Z",
		"berth_code_from": "AE RUW FERT",
		"berth_code_to": "AU MEL FERT Yarraville 6",
		"transit_code": null,
		"hub_code_from": "HB_Kandla",
		"hub_code_to": null,
		"available_from": 1,
		"available_to": 12,
		"ice_breaker": "N",
		"time_type_pol": "__time_type_pol__",
		"time_type_coefficient_pol": 1.3,
		"time_type_pod": null,
		"time_type_coefficient_pod": null,
		"route_name_alt": null,
		"transshipment_currency_code": null,
		"transshipment_to_del": null,
		"enabled_flag": "Y"
	}`,
}

var configFile = "./../../../deploy/config/app.global.yaml"
var crudService *Service // реализация CRUD сервиса
//var rowCase1 *_meta.Object

func initCrudService(configFile string) error {
    var err error
    var crudDbService *cruddbservice.Service        // реализация CRUD сервиса
    var crudDbServiceErrCh = make(chan error, 1)    // канал ошибок для CRUD сервиса
    var crudServiceErrCh = make(chan error, 1)      // канал ошибок для CRUD сервиса
    var crudCacheService *crudcacheservice.Service  // реализация CRUD cache сервиса
    var crudCacheServiceErrCh = make(chan error, 1) // канал ошибок для CRUD cache сервиса
    var globalCfg = &GlobalConfig{
        EnvConfigFile: os.Getenv(ENV_UTCE_CONFIG_FILE),
        EnvLogLevel:   os.Getenv(ENV_UTCE_LOG_LEVEL),
        EnvLogFile:    os.Getenv(ENV_UTCE_LOG_FILE),
    }

    if globalCfg.EnvConfigFile != "" {
        _log.Info("Load config file 'configfile'='" + globalCfg.EnvConfigFile + "' from environment 'UTCE_CONFIG_FILE'")
        configFile = globalCfg.EnvConfigFile
    }

    if err = globalCfg.LoadYamlConfig(configFile); err != nil {
        return err
    }

    // Настроим логирование
    //globalCfg.LoggerCfg.GlobalLevel = "DEBUG"
    //globalCfg.LoggerCfg.GlobalLevel = "INFO"
    globalCfg.LoggerCfg.GlobalLevel = "ERROR"
    if err = _log.SetGlobalConfig(globalCfg.LoggerCfg); err != nil {
        return err
    }

    ctx, _ := context.WithCancel(context.Background())

    // создаем сервис CRUD DB storage
    if crudDbService, err = cruddbservice.New(ctx, crudDbServiceErrCh, globalCfg.CrudDbServiceCfg); err != nil {
        return err
    }
    // создаем сервис CRUD Cache
    if crudCacheService, err = crudcacheservice.New(ctx, crudCacheServiceErrCh, globalCfg.CrudCacheServiceCfg); err != nil {
        return err
    }
    //// создаем сервис CRUD
    //if crudService, err = New(ctx, crudServiceErrCh, globalCfg.CrudServiceCfg, crudDbService, crudCacheService, model.GlobalMeta()); err != nil {
    //   return err
    //}
    // создаем сервис CRUD
    if crudService, err = New(ctx, crudServiceErrCh, globalCfg.CrudServiceCfg, crudDbService, crudCacheService, nil); err != nil {
        return err
    }
    return nil
}

// INTEL_DISABLE_EXT=ALL go.exe test -benchmem -run=^$ -bench ^BenchmarkCreateMarshal github.com/romapres2010/meta_api/pkg/meta_api/crudservice -count 5 -v
func BenchmarkCreateMarshal(b *testing.B) {

    // Инициализируем БД для теста
    if crudService == nil {
        if err := initCrudService(configFile); err != nil {
            return
        }
    }

    b.ResetTimer()
    b.SetBytes(200000)
    b.SetParallelism(2)
    //for i := 0; i < b.N; i++ {
    //	_, _, _ = crudService.CreateMarshal(nil, CreateRowTestCase1.EntityName, []byte(CreateRowTestCase1.RowData), "json", CreateRowTestCase1.QueryOptions)
    //}
    //b.StopTimer()

    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() { // The loop body is executed b.N times total across all goroutines
            //b.StopTimer()
            //// случайным образом выбираем PK
            //par := tests.args[rand.Intn(deptsPKlen)].Deptno
            //b.StartTimer()

            _, _, _ = crudService.CreateMarshal(nil, CreateRowTestCase1.EntityName, []byte(CreateRowTestCase1.RowData), "json", CreateRowTestCase1.QueryOptions)
            //if err != nil {
            //	b.Errorf("\n CreateMarshalt() - error crudService.CreateMarshalt(d.Deptno), param: %v/n %v", CreateRowTestCase1, fmt.Sprintf("%+v", err))
            //	return
            //}
        }
    })

    //// Останавливаем CRUD PostgreSQL сервис
    //if crudDbService != nil {
    //	if myerr := crudDbService.Shutdown(); myerr != nil {
    //		_log.ErrorAsInfo(myerr) // дополнительно логируем результат
    //	}
    //}
    //
    //// Останавливаем CRUD CacheService сервис
    //if crudCacheService != nil {
    //	if myerr := crudCacheService.Shutdown(); myerr != nil {
    //		_log.ErrorAsInfo(myerr) // дополнительно логируем результат
    //	}
    //}
    //
    //// Останавливаем CRUD service сервис
    //if crudService != nil {
    //	if myerr := crudService.Shutdown(); myerr != nil {
    //		_log.ErrorAsInfo(myerr) // дополнительно логируем результат
    //	}
    //}

}
