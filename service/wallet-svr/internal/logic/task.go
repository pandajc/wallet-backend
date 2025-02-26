package logic

import (
	"fmt"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

func StartTicker(stop <-chan struct{}, f func(), interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		defer func() {
			ticker.Stop()
			if err := recover(); err != nil {
				println(err)
			}
		}()
		for {
			select {
			case <-ticker.C:
				f()
			case <-stop:
				return
			}
		}
	}()

}

// CronManager cron管理器
type CronManager struct {
	cron     *cron.Cron
	jobMap   sync.Map // jobName -> EntryID 映射
	stopChan chan struct{}
}

// NewCronManager 创建新的cron管理器
func NewCronManager() *CronManager {
	c := &CronManager{
		stopChan: make(chan struct{}),
	}

	c.cron = cron.New(c.getDefaultOptions()...)
	c.cron.Start()
	return c
}

// getDefaultOptions 获取默认的cron选项
func (c *CronManager) getDefaultOptions() []cron.Option {
	return []cron.Option{
		cron.WithLocation(time.Local),
		cron.WithSeconds(),
		cron.WithChain(
			cron.Recover(cron.DefaultLogger),
		),
	}
}

// AddJob 添加定时任务
func (c *CronManager) AddJob(jobName string, spec string, cmd func()) (cron.EntryID, error) {

	if _, ok := c.jobMap.Load(jobName); ok {
		return 0, fmt.Errorf("jobName %s already exists", jobName)
	}

	// 添加任务到cron
	entryID, err := c.cron.AddFunc(spec, cmd)

	if err != nil {
		return 0, err
	}

	c.jobMap.Store(jobName, entryID)
	return entryID, nil
}

// RemoveJob 移除定时任务
func (c *CronManager) RemoveJob(jobID string) bool {
	if entryIDVal, exists := c.jobMap.Load(jobID); exists {
		entryID := entryIDVal.(cron.EntryID)
		c.cron.Remove(entryID)
		c.jobMap.Delete(jobID)
		return true
	}
	return false
}

// Stop 停止所有定时任务
func (c *CronManager) Stop() {
	c.cron.Stop()
	close(c.stopChan)
}

// GetEntries 获取所有定时任务
func (c *CronManager) GetEntries() []cron.Entry {
	return c.cron.Entries()
}

// GetEntry 获取指定任务
func (c *CronManager) GetEntry(jobID string) *cron.Entry {
	if entryIDVal, exists := c.jobMap.Load(jobID); exists {
		entryID := entryIDVal.(cron.EntryID)
		entry := c.cron.Entry(entryID)
		return &entry
	}
	return nil
}

// Clear 清空所有定时任务
func (c *CronManager) Clear() {
	c.jobMap.Range(func(key, value interface{}) bool {
		c.jobMap.Delete(key)
		return true
	})
	c.cron.Stop()
	c.cron = cron.New(c.getDefaultOptions()...)
	c.cron.Start()
}
