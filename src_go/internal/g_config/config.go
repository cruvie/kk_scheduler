package g_config

import (
	"context"
	"log/slog"
	"os"

	"gitee.com/cruvie/kk_kit/go/kk_env"
	"gitee.com/cruvie/kk_kit/go/kk_pg"
	"gitee.com/cruvie/kk_kit/go/kk_stage"
	"github.com/cruvie/kk_scheduler/src_go/internal/models"
	"github.com/cruvie/kk_scheduler/src_go/internal/models/query"
	toml "github.com/pelletier/go-toml/v2"
)

func init() {
	kk_env.SetEnv(kk_env.Env(os.Getenv("KK_Schedule")))
}

var Config config

type config struct {
	HttpPort   int
	GrpcPort   int
	WebPort    int
	Store      storeConfig
	ConfigSlog *kk_stage.ConfigLog `toml:"-"`
}

type storeConfig struct {
	Choose string
	PG     *pgStoreConfig
}

// pgStoreConfig mirrors the [Store.PG] table. The historical key for the primary
// connection is `DSN`, which maps onto kk_pg.Config.Source.
type pgStoreConfig struct {
	DSN      kk_pg.PostgresDSN
	Replicas []kk_pg.PostgresDSN
}

func (x *pgStoreConfig) toPgConfig() *kk_pg.Config {
	return &kk_pg.Config{
		Source:   x.DSN,
		Replicas: x.Replicas,
	}
}

func InitConfig() *kk_stage.Stage {
	data, err := os.ReadFile("config.toml")
	if err != nil {
		slog.Error("unable to read config.toml", "err", err)
		panic(err)
	}

	err = toml.Unmarshal(data, &Config)
	if err != nil {
		slog.Error("unable to decode config.toml", "err", err)
		panic(err)
	}

	stage := kk_stage.NewStage(context.Background(), "kk_scheduler")
	{
		Config.ConfigSlog = &kk_stage.ConfigLog{
			Lumberjack: kk_stage.DefaultLogConfig("kk_scheduler"),
			Format:     kk_stage.FormatJSON,
		}
		Config.ConfigSlog.Init()
	}
	{
		switch Config.Store.Choose {
		case "PG":
			pg := Config.Store.PG.toPgConfig()
			models.InitDB(stage, pg)
			pg.Init(stage)
			query.SetDefault(kk_pg.GormClient)
		default:
			panic("store choose error")
		}
	}
	return stage
}

func CloseConfig() {
	{
		switch Config.Store.Choose {
		case "PG":
			Config.Store.PG.toPgConfig().Close()
		default:
			panic("store choose error")
		}
	}
	Config.ConfigSlog.Close()
}
