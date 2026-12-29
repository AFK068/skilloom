package skills

import (
	"fmt"

	"go.uber.org/fx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/AFK068/skilloom/evolution/internal/config"
	pb "github.com/AFK068/skilloom/evolution/internal/pb/skills"
)

type Deps struct {
	fx.In

	Cfg config.Config
	LC  fx.Lifecycle
}

type Client struct {
	cfg config.SkillsConfig
	api pb.SkillsServiceClient
}

func New(d Deps) (*Client, error) {
	cfg := d.Cfg.Skills
	conn, err := grpc.NewClient(cfg.Addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("create skills client: %w", err)
	}

	d.LC.Append(fx.StopHook(conn.Close))

	return &Client{
		cfg: cfg,
		api: pb.NewSkillsServiceClient(conn),
	}, nil
}
