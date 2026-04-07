package user

import (
	"context"

	v1 "practice-core/api/user/v1"
	usersvc "practice-core/internal/service/user"
)

// Create creates a user
func (c *ControllerV1) Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error) {
	status := 1
	if req.Status != nil {
		status = *req.Status
	}
	sex := 0
	if req.Sex != nil {
		sex = *req.Sex
	}
	id, err := c.userSvc.Create(ctx, usersvc.CreateInput{
		Username: req.Username,
		Password: req.Password,
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		Sex:      sex,
		Status:   status,
		Remark:   req.Remark,
		DeptId:   req.DeptId,
		PostIds:  req.PostIds,
		RoleIds:  req.RoleIds,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateRes{Id: id}, nil
}