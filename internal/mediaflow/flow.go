package mediaflow

import (
	"media-transcoding/internal/mediastate"
	"time"
)

type DeadlineController struct{ Gate *mediastate.DeadlineGate }

func (c *DeadlineController) Reset(first, current time.Duration) <-chan int {
	c.Gate.Arm(1, first)
	c.Gate.Arm(2, current)
	return c.Gate.Events()
}
