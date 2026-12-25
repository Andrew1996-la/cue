package users_postgres_repository

import core_postgres_pool "github.com/Andrew1996-la/cue/interanl/core/repostitory/postgres/pool"

type UserRepository struct {
	pool core_postgres_pool.Pool
}

func NewUserRepository(
	pool core_postgres_pool.Pool,
) *UserRepository {
	return &UserRepository{
		pool: pool,
	}
}
