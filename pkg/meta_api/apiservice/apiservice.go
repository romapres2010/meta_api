package apiservice

import (
	"context"
	"fmt"
	_recover "github.com/romapres2010/meta_api/pkg/common/recover"
	"reflect"
	"sync"

	_err "github.com/romapres2010/meta_api/pkg/common/error"
	_log "github.com/romapres2010/meta_api/pkg/common/logger"
	_meta "github.com/romapres2010/meta_api/pkg/common/meta"
	_validator "github.com/romapres2010/meta_api/pkg/common/validator"

	cache "github.com/romapres2010/meta_api/pkg/meta_api/cacheservice"
	storage "github.com/romapres2010/meta_api/pkg/meta_api/storageservice"
)

// Config конфигурационные настройки
type Config struct {
	PopulateCacheOnStart bool              `yaml:"populate_cahe_on_start" json:"populate_cahe_on_start"`
	QueryOption          QueryOptionConfig `yaml:"query_option" json:"query_option"`
	Meta                 *_meta.Meta       `yaml:"meta" json:"meta"`
}

type QueryOptionConfig struct {
	Delimiter        string `yaml:"delimiter" json:"delimiter"`                   // [] разделить для определения спец параметров
	Fields           string `yaml:"fields" json:"fields"`                         // [fields] фильтрация список полей в ответе
	SkipCache        string `yaml:"skip_cache" json:"skip_cache"`                 // [skip_cache] принудительно считать из внешнего источника
	UseCache         string `yaml:"use_cache" json:"use_cache"`                   // [use_cache] принудительно использовать кеширование - имеет приоритет над skip_cache
	EmbedError       string `yaml:"embed_error" json:"embed_error"`               // [embed_error] встраивать отдельные типы некритичных ошибок в текст ответа
	CascadeUp        string `yaml:"cascade_up" json:"cascade_up"`                 // [cascade_up] сколько уровней вверх по FK
	CascadeDown      string `yaml:"cascade_down" json:"cascade_down"`             // [cascade_down] сколько уровней вниз по FK
	TxExternal       string `yaml:"tx" json:"tx"`                                 // [tx] идентификатор внешней транзакции
	IgnoreExtraField string `yaml:"ignore_extra_field" json:"ignore_extra_field"` // [ignore_extra_field] игнорировать лишние поля в параметрах запроса
	NameFormat       string `yaml:"name_format" json:"name_format"`               // [name_format] формат именования полей в параметрах запроса 'json', 'yaml', 'xml', 'xsl', 'name'
	OutFormat        string `yaml:"out_format" json:"out_format"`                 // [out_format] формат вывода результата 'json', 'yaml', 'xml', 'xsl'
	OutTrace         string `yaml:"out_trace" json:"out_trace"`                   // [out_trace] вывод трассировки
	DbOrder          string `yaml:"db_order" json:"db_order"`                     // [db_order] последовательность сортировки строк в ответе
	Validate         string `yaml:"validate" json:"validate"`                     // [validate] проверка данных
	MultiRow         string `yaml:"multi_row" json:"multi_row"`                   // [multi_row] признак многострочной обработки
}

// Service represent API service
type Service struct {
	ctx    context.Context    // корневой контекст при инициации сервиса
	cancel context.CancelFunc // функция закрытия глобального контекста
	cfg    *Config            // конфигурационные параметры
	errCh  chan<- error       // канал ошибок
	stopCh chan struct{}      // канал подтверждения об успешном закрытии сервиса

	meta       *_meta.Meta                // метаданные сервиса
	storageMap map[string]storage.Service // Сервисы внешнего хранения данных
	cache      cache.CacheService         // Сервис кеширования данных
	validator  *_validator.Validator      // Валидатор модели данных, настроенный по правилам

	mx sync.RWMutex
}

// New returns a new Service
func New(ctx context.Context, errCh chan<- error, cfg *Config, storageMap map[string]storage.Service, cache cache.CacheService, gMeta *_meta.Meta) (*Service, error) {
	var err error
	var requestID = _err.ERR_UNDEFINED_ID

	_log.Info("Creating new API service")

	{ // входные проверки
		if cfg == nil {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if cfg == nil {}").PrintfError()
		}
		if cache == nil {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, requestID, "if cache == nil {}").PrintfError()
		}
	} // входные проверки

	// Создаем новый сервис
	service := &Service{
		cfg:    cfg,
		errCh:  errCh,
		cache:  cache,
		stopCh: make(chan struct{}, 1), // канал подтверждения об успешном закрытии сервиса
		meta:   _meta.NewMeta(),
	}

	// storage могут регистрироваться позже
	if storageMap != nil {
		service.storageMap = storageMap
	} else {
		service.storageMap = make(map[string]storage.Service)
	}

	service.meta.Status = _meta.STATUS_ENABLED
	service.meta.Name = "API Service meta"

	if gMeta != nil {
		// copy of gMeta
		for _, entity := range gMeta.Entities {
			if entity != nil {
				if err = service.meta.Set(entity, false, false); err != nil {
					return nil, err
				}
			}
		}
	}

	// copy of cfg.Meta
	if cfg.Meta != nil {
		for _, entity := range cfg.Meta.Entities {
			if entity != nil {
				if err = service.meta.Set(entity, true, false); err != nil {
					return nil, err
				}
			}
		}
	}

	if err = service.meta.Init(); err != nil {
		return nil, err
	}

	// настроим валидатор
	if err = service.InitValidator(); err != nil {
		return nil, err
	}

	// создаем контекст с отменой
	if ctx == nil {
		service.ctx, service.cancel = context.WithCancel(context.Background())
	} else {
		service.ctx, service.cancel = context.WithCancel(ctx)
	}

	_log.Info("API service was created")
	return service, nil
}

func (s *Service) getStorage(name string) (storage.Service, error) {
	if s != nil && s.storageMap != nil && name != "" {
		if db, ok := s.storageMap[name]; ok {
			return db, nil
		} else {
			return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Storage with name '%s' does not registered", name)).PrintfError()
		}
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if s != nil && s.storageMap != nil && name != \"\" {}", []interface{}{s, name}).PrintfError()
}

func (s *Service) RegisterStorages(storageMap map[string]storage.Service) (err error) {
	if s != nil && s.storageMap != nil && storageMap != nil {
		for name, strg := range storageMap {
			if err = s.RegisterStorage(name, strg); err != nil {
				return err
			}
		}
		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if s != nil && s.storageMap != nil && storageMap != nil {}", []interface{}{s, storageMap}).PrintfError()
}

func (s *Service) RegisterStorage(name string, storage storage.Service) (err error) {
	if s != nil && s.storageMap != nil && storage != nil {
		if _, ok := s.storageMap[name]; ok {
			return _err.NewTyped(_err.ERR_ERROR, _err.ERR_UNDEFINED_ID, fmt.Sprintf("Storage with name '%s' already exists", name))
		} else {
			s.storageMap[name] = storage
		}
		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if s != nil && s.storageMap != nil && storage != nil {}", []interface{}{s, storage}).PrintfError()
}

func (s *Service) InitValidator() (err error) {
	if s != nil {
		_log.Info("START: Configure validator")

		s.mx.RLock()
		defer s.mx.RUnlock()

		return s.initValidatorUnsafe()
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if s != nil {}", []interface{}{s}).PrintfError()
}

func (s *Service) initValidatorUnsafe() (err error) {
	if s != nil {

		if s.validator, err = _validator.NewValidator(s.meta, true); err != nil {
			return err
		} else {
			_log.Info("START: Configure validator")

			// Настроим правила валидации для каждой сущности - настраивать нужно на динамически созданные структуры
			for _, entity := range s.meta.Entities {

				_, row, err := entity.NewStruct(nil, entity.DefTypeCacheKey())
				if err != nil {
					return nil
				}
				rules := entity.ValidationRules()
				s.validator.RegisterValidationRules(entity.ValidationRules(), row.Value)

				_log.Debug("RegisterValidationRules: externalId, entity.Name, entity.Type, rules", _err.ERR_UNDEFINED_ID, entity.Name, reflect.TypeOf(row), rules)
			}
		}
		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if s != nil {}", []interface{}{s}).PrintfError()
}

func (s *Service) metaLock() {
	if s != nil && s.meta != nil {
		s.mx.Lock()
		//_log.Info("After Service lock")
		defer s.mx.Unlock()

		s.meta.Lock()
		//_log.Info("After Meta lock")
	}
}

func (s *Service) metaUnLock() {
	if s != nil && s.meta != nil {
		s.meta.Unlock()
		//_log.Info("After Meta UnLock")
	}
}

func (s *Service) metaRLock() {
	if s != nil && s.meta != nil {
		s.mx.RLock()
		defer s.mx.RUnlock()

		s.meta.RLock()
	}
}

func (s *Service) metaRUnLock() {
	if s != nil && s.meta != nil {
		s.meta.RUnlock()
	}
}

//func (s *Service) Meta() *_meta.Meta {
//	if s != nil {
//		s.mx.RLock()
//		defer s.mx.RUnlock()
//
//		return s.meta
//	}
//	_ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if s != nil {}", []interface{}{s}).PrintfError()
//	return nil
//}

func (s *Service) GetEntity(entityName string) *_meta.Entity {
	if s != nil && s.meta != nil {
		s.mx.RLock()
		defer s.mx.RUnlock()

		return s.meta.GetEntity(entityName)
		//return s.getEntityUnsafe(entityName)
	}
	_ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if s != nil && s.meta != nil {}", []interface{}{s}).PrintfError()
	return nil
}

func (s *Service) getEntityUnsafe(entityName string) *_meta.Entity {
	if s != nil && s.meta != nil {
		return s.meta.GetEntityUnsafe(entityName)
	}
	_ = _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if s != nil && s.meta != nil {}", []interface{}{s}).PrintfError()
	return nil
}

//func (s *Service) SetEntity(entity *_meta.Entity) error {
//	if s != nil && s.meta != nil {
//
//		_log.Info("START: entityName", entity.Name)
//		s.mx.Lock()
//		defer s.mx.Unlock()
//		_log.Info("START - after lock: entityName", entity.Name)
//
//		if err := s.meta.Set(entity, true, true); err != nil {
//			return err
//		}
//
//		if s.cache != nil {
//			s.cache.Clear(entity)
//		}
//
//		return nil
//	}
//	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if s != nil && s.meta != nil {}", []interface{}{s}).PrintfError()
//}

func (s *Service) setEntityFromDefinitionUnsafe(definition *_meta.Definition) (entity *_meta.Entity, err error) {
	if s != nil && s.meta != nil {

		_log.Info("START: entityName", definition.Name)

		// Сохраним предыдущее состояние, если ошибка, то восстановим
		copyMeta := s.meta.Backup()

		// Функция восстановления после паники
		defer func() {
			r := recover()
			if r != nil {
				s.meta.Restore(copyMeta)
				err = _recover.GetRecoverError(r, _err.ERR_UNDEFINED_ID, "setEntityFromDefinitionUnsafe", entity.Name)
			}
		}()

		entity, err = s.meta.SetEntityFromDefinitionUnsafe(definition, true, true)
		if err != nil {
			s.meta.Restore(copyMeta)
			return nil, err
		}

		// Полность инициируем всю meta
		if err = s.meta.InitUnsafe(); err != nil {
			s.meta.Restore(copyMeta)
			return nil, err
		}

		if s.cache != nil {
			s.cache.Clear(entity)
		}

		return entity, nil
	}
	return nil, _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if s != nil && s.meta != nil {}", []interface{}{s}).PrintfError()
}

func (s *Service) setEntityUnsafe(entity *_meta.Entity) error {
	if s != nil && s.meta != nil {

		_log.Info("START: entityName", entity.Name)

		if err := s.meta.SetEntityUnsafe(entity, true, true); err != nil {
			return err
		}

		if s.cache != nil {
			s.cache.Clear(entity)
		}

		return nil
	}
	return _err.NewTyped(_err.ERR_INCORRECT_CALL_ERROR, _err.ERR_UNDEFINED_ID, "if s != nil && s.meta != nil {}", []interface{}{s}).PrintfError()
}

// Shutdown shutting down service
func (s *Service) Shutdown() (err error) {
	_log.Info("Shutdown API service")

	//s.mx.Lock()
	//defer s.mx.Unlock()

	defer s.cancel() // закрываем контекст

	_log.Info("Meta API service shutdown successfully")
	return
}
