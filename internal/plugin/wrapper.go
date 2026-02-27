package plugin

import (
	"context"
	"embed"

	"github.com/hashicorp/go-hclog"
	"github.com/shutwt/hoshikuzu-plugin-iot/ent"
	"github.com/shutwt/hoshikuzu-plugin-iot/pkg/iot"
)

type IoTPluginWrapper struct {
	impl   *iot.IoTPluginImpl
	logger hclog.Logger
}

func NewIoTPlugin(dataDir, dbPath string, logger hclog.Logger, assetsFS embed.FS) (*IoTPluginWrapper, error) {
	client, err := ent.Open("sqlite3", "file:"+dbPath+"?cache=shared&_fk=1")
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		return nil, err
	}

	storage := iot.NewEntStorage(client)
	embedFS := iot.NewEmbedFSImpl(assetsFS)

	impl := iot.NewIoTPluginImpl(logger, dataDir, storage, embedFS)

	return &IoTPluginWrapper{
		impl:   impl,
		logger: logger,
	}, nil
}

func (w *IoTPluginWrapper) GetImpl() *iot.IoTPluginImpl {
	return w.impl
}
