// Package observeorm 实现 Goark ORM 的可观测接入。
//
// 本包负责把 ORM 执行过程中的命名空间、语句标识、命令类型、
// 执行结果和耗时转换为统一观测信号，不改变 ORM 的业务语义。
package observeorm
