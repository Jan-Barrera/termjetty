package app

import (
	"log/slog"
	"os"

	"github.com/Jan-Barrera/termjetty/internal/config"
	"github.com/Jan-Barrera/termjetty/internal/credentials"
	"github.com/Jan-Barrera/termjetty/internal/hosts"
	"github.com/Jan-Barrera/termjetty/internal/sessions"
	"github.com/Jan-Barrera/termjetty/internal/sshclient"
	"github.com/Jan-Barrera/termjetty/internal/storage"
)

func New() (*Service, error) {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))

	dbPath, err := config.DatabasePath()
	if err != nil {
		return nil, err
	}
	db, err := storage.Open(dbPath)
	if err != nil {
		return nil, err
	}
	_ = db // kept open for app lifetime via service

	knownPath, err := config.KnownHostsPath()
	if err != nil {
		return nil, err
	}

	vault := credentials.NewVault()
	repo := hosts.NewRepository(db)
	hostSvc := hosts.NewService(repo, vault)

	svc := &Service{
		hosts:       hostSvc,
		hostKeys:    sshclient.NewHostKeyStore(knownPath),
		credWaiters: map[string]chan credResponse{},
	}
	auth := newCredentialResolver(svc, vault)
	svc.sessions = sessions.NewManager(repo, auth, svc.hostKeys, svc.emit)
	return svc, nil
}