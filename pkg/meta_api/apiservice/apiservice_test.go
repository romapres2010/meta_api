package apiservice

import (
    "context"
    "os"
    "testing"
    "time"

    "gopkg.in/yaml.v3"

    _err "github.com/romapres2010/meta_api/pkg/common/error"
    _log "github.com/romapres2010/meta_api/pkg/common/logger"
    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
    _metrics "github.com/romapres2010/meta_api/pkg/common/metrics"

    apicacheservice "github.com/romapres2010/meta_api/pkg/meta_api/cacheristretto"
    apidbservice "github.com/romapres2010/meta_api/pkg/meta_api/storagedb"
    apidbstorage "github.com/romapres2010/meta_api/pkg/meta_api/storagedb"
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
    LoggerCfg          _log.Config             `yaml:"logger" json:"logger"`                 // конфигурация сервиса логирования
    ApiServiceCfg      *Config                 `yaml:"api_service" json:"api_service"`       // конфигурация API сервиса
    ApiCacheServiceCfg *apicacheservice.Config `yaml:"api_cache" json:"api_cache"`           // конфигурация API Cache сервиса
    ApiDbStorageCfg    *apidbstorage.Config    `yaml:"api_db_storage" json:"api_db_service"` // конфигурация API сервиса БД
    MetricsCfg         _metrics.Config         `yaml:"metrics" json:"metrics"`               // конфигурация сбора метрик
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
                        _ = _err.WithCauseTyped(_err.ERR_COMMON_ERROR, _err.ERR_UNDEFINED_ID, err, "config.loadYamlConfig -> os.File.Close()").PrintfError()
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

type RowTestCase struct {
    EntityName   string
    QueryOptions _meta.QueryOptions
    RowData      string
}

var CreateRowTestCase1 = RowTestCase{
    EntityName: "Asset",
    QueryOptions: _meta.QueryOptions{
        "[fields]":             "ExternalId",
        "[from_entity]":        "Asset",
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
        "[validate]":           "false",
        "[multi_row]":          "false",
        "[persist]":            "false",
        "[skip_calculation]":   "true",
    },
    RowData: `
	{
        "asset_class_id": "7f24a723-10d1-6412-ca41-e26801c9af53",
        "division_owner_id": null,
        "division_service_id": null,
        "asset_criticality_id": null,
        "asset_type_id": "a9da86ad-1c92-a9bb-2a69-2da6d7a4b10b",
        "asset_status_id": null,
        "parent_id": "6b1c4ac0-e489-54ee-e775-ad5e5ff1bc4e",
        "parent_full_code": null,
        "full_code": "ЮДГ.ФП.ИТД.СГЭ",
        "id": "cb1b859f-2e73-73ba-8753-016c723077cc",
        "code": "СГЭ",
        "name": "Служба главного энергетика",
        "description": null,
        "version": 9,
        "created_by": "admin",
        "created_date": "2023-01-23T15:50:14.51Z",
        "last_modified_by": "admin",
        "last_modified_date": "2023-01-31T22:09:06.194Z"
    }`,
}

var configFile = "./../../../cmd/app/cfg/app.global.yaml"
var entityConfigFile = "./global_entities.yaml"
var apiService *Service // реализация API сервиса

func initApiService(configFile string) error {
    var err error
    var apiDbStorage *apidbservice.Service         // реализация API сервиса
    var apiDbServiceErrCh = make(chan error, 1)    // канал ошибок для API сервиса
    var apiServiceErrCh = make(chan error, 1)      // канал ошибок для API сервиса
    var apiCacheService *apicacheservice.Service   // реализация API globalCache сервиса
    var apiCacheServiceErrCh = make(chan error, 1) // канал ошибок для API globalCache сервиса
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
    globalCfg.ApiServiceCfg.EntityConfigFile = entityConfigFile
    if err = _log.SetGlobalConfig(globalCfg.LoggerCfg); err != nil {
        return err
    }

    ctx, _ := context.WithCancel(context.Background())

    // создаем сервис API DB storage
    if apiDbStorage, err = apidbservice.New(ctx, apiDbServiceErrCh, globalCfg.ApiDbStorageCfg); err != nil {
        return err
    }
    // создаем сервис API Cache
    if apiCacheService, err = apicacheservice.New(ctx, apiCacheServiceErrCh, globalCfg.ApiCacheServiceCfg); err != nil {
        return err
    }
    //// создаем сервис API
    //if apiService, err = New(ctx, apiServiceErrCh, globalCfg.ApiServiceCfg, apiDbStorage, apiCacheService, model.GlobalMeta()); err != nil {
    //   return err
    //}
    // создаем сервис API
    if apiService, err = New(ctx, apiServiceErrCh, globalCfg.ApiServiceCfg, nil, apiCacheService, nil); err != nil {
        return err
    } else {
        // Регистрируем DB storage
        if err = apiService.RegisterStorages(apiDbStorage.StorageServiceMap()); err != nil {
            return err
        }
    }
    return nil
}

// INTEL_DISABLE_EXT=ALL go.exe test -benchmem -run=^$ -bench ^BenchmarkCreateMarshal github.com/romapres2010/meta_api/pkg/meta_api/apiservice -count 5 -v
func BenchmarkCreateMarshal(b *testing.B) {

    // Инициализируем БД для теста
    if apiService == nil {
        if err := initApiService(configFile); err != nil {
            return
        }
    }

    b.ResetTimer()
    b.SetBytes(200000)
    b.SetParallelism(2)
    //for i := 0; i < b.N; i++ {
    //	_, _, _ = apiService.CreateMarshal(nil, CreateRowTestCase1.EntityName, []byte(CreateRowTestCase1.RowData), "json", CreateRowTestCase1.QueryOptionsParse)
    //}
    //b.StopTimer()

    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() { // The loop body is executed b.N times total across all goroutines
            //b.StopTimer()
            //// случайным образом выбираем PK
            //par := tests.args[rand.Intn(deptsPKlen)].Deptno
            //b.StartTimer()

            _, _, _, _ = apiService.CreateMarshal(context.Background(), CreateRowTestCase1.EntityName, []byte(CreateRowTestCase1.RowData), "json", CreateRowTestCase1.QueryOptions)
            //if err != nil {
            //	b.Errorf("\n CreateMarshalt() - error apiService.CreateMarshalt(d.Deptno), param: %v/n %v", CreateRowTestCase1, fmt.Sprintf("%+v", err))
            //	return
            //}
        }
    })

    //// Останавливаем API PostgreSQL сервис
    //if apiDbService != nil {
    //	if myerr := apiDbService.Shutdown(); myerr != nil {
    //		_log.ErrorAsInfo(myerr) // дополнительно логируем результат
    //	}
    //}
    //
    //// Останавливаем API CacheService сервис
    //if apiCacheService != nil {
    //	if myerr := apiCacheService.Shutdown(); myerr != nil {
    //		_log.ErrorAsInfo(myerr) // дополнительно логируем результат
    //	}
    //}
    //
    //// Останавливаем API service сервис
    //if apiService != nil {
    //	if myerr := apiService.Shutdown(); myerr != nil {
    //		_log.ErrorAsInfo(myerr) // дополнительно логируем результат
    //	}
    //}

}

// INTEL_DISABLE_EXT=ALL go.exe test -benchmem -run=^$ -bench ^BenchmarkConvertMarshal github.com/romapres2010/meta_api/pkg/meta_api/apiservice -count 5 -v
func BenchmarkConvertMarshal(b *testing.B) {

    // Инициализируем БД для теста
    if apiService == nil {
        if err := initApiService(configFile); err != nil {
            return
        }
    }

    b.ResetTimer()
    b.SetBytes(200000)
    b.SetParallelism(2)

    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() { // The loop body is executed b.N times total across all goroutines
            //b.StopTimer()
            //// случайным образом выбираем PK
            //par := tests.args[rand.Intn(deptsPKlen)].Deptno
            //b.StartTimer()

            _, _, _ = apiService.ConvertMarshal(context.Background(), ConvertRowTestCase1.EntityName, []byte(ConvertRowTestCase1.RowData), "json", ConvertRowTestCase1.QueryOptions)
            //_, _, _ = apiService.ConvertMarshal(nil, ConvertRowTestCase2.EntityName, []byte(ConvertRowTestCase2.RowData), "json", ConvertRowTestCase2.QueryOptions)
            //if err != nil {
            //	b.Errorf("\n CreateMarshalt() - error apiService.CreateMarshalt(d.Deptno), param: %v/n %v", CreateRowTestCase1, fmt.Sprintf("%+v", err))
            //	return
            //}
        }
    })
}

var ConvertRowTestCase1 = RowTestCase{
    EntityName: "Asset",
    QueryOptions: _meta.QueryOptions{
        //"[fields]":             "ExternalId",
        "[from_entity]":        "Asset",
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
        "[validate]":           "false",
        "[multi_row]":          "true",
        "[persist]":            "false",
        //"[filter.]":            ".Code in ['ЮДГ','СГЭ']",
    },
    RowData: ConvertRowTestCase1Data,
}

var ConvertRowTestCase2 = RowTestCase{
    EntityName: "Asset",
    QueryOptions: _meta.QueryOptions{
        //"[fields]":             "ExternalId",
        "[from_entity]":        "Asset",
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
        "[validate]":           "false",
        "[multi_row]":          "true",
        "[persist]":            "false",
        "[filter.]":            ".Code in ['ЮДГ','СГЭ']",
    },
    RowData: ConvertRowTestCase2Data,
}

// INTEL_DISABLE_EXT=ALL go.exe test -benchmem -run=^$ -bench ^BenchmarkSelectMarshal github.com/romapres2010/meta_api/pkg/meta_api/apiservice -count 5 -v
func BenchmarkSelectMarshal(b *testing.B) {

    // Инициализируем БД для теста
    if apiService == nil {
        if err := initApiService(configFile); err != nil {
            return
        }
    }

    b.ResetTimer()
    b.SetBytes(200000)
    b.SetParallelism(2)

    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() { // The loop body is executed b.N times total across all goroutines
            //b.StopTimer()
            //// случайным образом выбираем PK
            //par := tests.args[rand.Intn(deptsPKlen)].Deptno
            //b.StartTimer()

            _, _, _, _, _ = apiService.SelectMarshal(context.Background(), SelectRowTestCase1.EntityName, "json", SelectRowTestCase1.QueryOptions)
            //_, _, _ = apiService.ConvertMarshal(nil, ConvertRowTestCase2.EntityName, []byte(ConvertRowTestCase2.RowData), "json", ConvertRowTestCase2.QueryOptions)
            //if err != nil {
            //	b.Errorf("\n CreateMarshalt() - error apiService.CreateMarshalt(d.Deptno), param: %v/n %v", CreateRowTestCase1, fmt.Sprintf("%+v", err))
            //	return
            //}
        }
    })
}

var SelectRowTestCase1 = RowTestCase{
    EntityName: "AssetFilter",
    QueryOptions: _meta.QueryOptions{
        //"[fields]":             "ExternalId",
        "[from_entity]":        "Asset",
        "[skip_cache]":         "false",
        "[use_cache]":          "true",
        "[embed_error]":        "true",
        "[cascade_up]":         "1",
        "[cascade_down]":       "3",
        "[name_format]":        "name",
        "[out_format]":         "json",
        "[out_trace]":          "false",
        "[ignore_extra_field]": "true",
        "[db_order]":           "",
        "[validate]":           "true",
        "[multi_row]":          "true",
        "[persist]":            "false",
        "[filter.]":            ".IsParent",
    },
    RowData: ConvertRowTestCase1Data,
}
