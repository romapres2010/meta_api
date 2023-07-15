package storageservice

import (
    "context"

    _meta "github.com/romapres2010/meta_api/pkg/common/meta"
)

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

// StorageService - интерфейс обработки данных на стороне хранения (реляционная БД, ...)
type StorageService interface {
    Create(ctx context.Context, requestID uint64, txExternalId uint64, rowIn *_meta.Object, rowOut *_meta.Object) (err error)
    Get(ctx context.Context, requestID uint64, txExternalId uint64, rowOut *_meta.Object, queryOptions QueryOptions, key *_meta.Key, keyArgs ...interface{}) (exists bool, err error)
    Select(ctx context.Context, requestID uint64, txExternalId uint64, rowsOut *_meta.Object, queryOptions QueryOptions, key *_meta.Key, keyArgs ...interface{}) (exists bool, err error)
}
