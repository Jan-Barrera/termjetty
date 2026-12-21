package hosts

import (
	"context"

	"github.com/Jan-Barrera/termjetty/internal/credentials"
)

type Service struct {
	repo  *Repository
	vault credentials.Vault
}

func NewService(repo *Repository, vault credentials.Vault) *Service {
	return &Service{repo: repo, vault: vault}
}

func (s *Service) List(ctx context.Context, query string) ([]HostDTO, error) {
	list, err := s.repo.List(ctx, query)
	if err != nil {
		return nil, err
	}
	out := make([]HostDTO, len(list))
	for i, h := range list {
		out[i] = ToDTO(h)
	}
	return out, nil
}

func (s *Service) Get(ctx context.Context, id string) (HostDTO, error) {
	h, err := s.repo.Get(ctx, id)
	if err != nil {
		return HostDTO{}, err
	}
	return ToDTO(h), nil
}

func (s *Service) Create(ctx context.Context, in HostInput) (HostDTO, error) {
	h, err := s.repo.Create(ctx, in, nil)
	if err != nil {
		return HostDTO{}, err
	}
	if in.Secret != nil && *in.Secret != "" {
		r := credentials.NewRef(h.ID)
		if err := s.vault.Store(r, *in.Secret); err != nil {
			_ = s.repo.Delete(ctx, h.ID)
			return HostDTO{}, err
		}
		h, err = s.repo.Update(ctx, h.ID, in, &r, false)
		if err != nil {
			return HostDTO{}, err
		}
	}
	return ToDTO(h), nil
}

func (s *Service) Update(ctx context.Context, id string, in HostInput) (HostDTO, error) {
	var ref *string
	clear := false
	if in.Secret != nil {
		if *in.Secret == "" {
			clear = true
		} else {
			r := credentials.NewRef(id)
			if err := s.vault.Store(r, *in.Secret); err != nil {
				return HostDTO{}, err
			}
			ref = &r
		}
	}
	h, err := s.repo.Update(ctx, id, in, ref, clear)
	if err != nil {
		return HostDTO{}, err
	}
	return ToDTO(h), nil
}

func (s *Service) Delete(ctx context.Context, id string, deleteCredential bool) error {
	if deleteCredential {
		_ = s.vault.Delete(credentials.NewRef(id))
		_ = s.vault.Delete(credentials.NewRef(id + "-keypass"))
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) Repository() *Repository { return s.repo }