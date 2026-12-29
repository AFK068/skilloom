package skills

import (
	"context"
	"fmt"

	pb "github.com/AFK068/skilloom/evolution/internal/pb/skills"
)

func (c *Client) Check(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()

	res, err := c.api.Check(ctx, &pb.CheckRequest{})
	if err != nil {
		return false, fmt.Errorf("check skills: %w", err)
	}

	return res.GetOk(), nil
}
