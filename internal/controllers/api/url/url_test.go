package url

import (
	"testing"

	"github.com/nekomeowww/hyphen/internal/lib"
	"github.com/nekomeowww/hyphen/internal/models/urls"
	"github.com/nekomeowww/hyphen/internal/testutil"
	"go.uber.org/fx"
)

type lifecycle struct{}

func (l *lifecycle) Append(hook fx.Hook) {}

func newTestController(t *testing.T) *Controller {
	t.Helper()

	bbolt := testutil.NewBBolt(t)

	logger, err := lib.NewLogger()(lib.NewLoggerParam{
		Lifecycle: &lifecycle{},
	})
	if err != nil {
		t.Fatalf("create test logger: %v", err)
	}

	return &Controller{
		BBolt: bbolt,
		URLs: urls.NewURLModel()(urls.NewURLModelParam{
			Logger: logger,
			BBolt:  bbolt,
		}),
	}
}
