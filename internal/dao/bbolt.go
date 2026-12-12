package dao

import (
	"go.etcd.io/bbolt"
	"go.uber.org/fx"
)

type NewBBoltParam struct {
	fx.In
}

type BBolt struct {
	*bbolt.DB
}

func NewBBolt(path string) func(NewBBoltParam) (*BBolt, error) {
	return func(param NewBBoltParam) (*BBolt, error) {
		bboltDB, err := bbolt.Open(path, 0600, nil)
		if err != nil {
			return nil, err
		}

		return &BBolt{
			DB: bboltDB,
		}, nil
	}
}
