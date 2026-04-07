package plugin

import (
	"context"

	"practice-core/api/plugin/v1"
)

// Disable updates plugin status to disabled.
func (c *ControllerV1) Disable(ctx context.Context, req *v1.DisableReq) (res *v1.DisableRes, err error) {
	if err = c.pluginSvc.UpdateStatus(ctx, req.Id, 0); err != nil {
		return nil, err
	}

	return &v1.DisableRes{Id: req.Id, Enabled: 0}, nil
}
