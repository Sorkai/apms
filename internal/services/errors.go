package services

import "errors"

var (
	ErrForbidden    = errors.New("禁止访问")
	ErrNotFound     = errors.New("未找到资源")
	ErrInvalidState = errors.New("无效状态")
	ErrConflict     = errors.New("资源冲突")
)
