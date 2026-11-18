package command_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/opencloud-eu/opencloud/services/search/pkg/command"
	"github.com/opencloud-eu/opencloud/services/search/pkg/config"
)

var _ = Describe("Server", func() {
	It("refuses a content analysis file with the bleve engine", func() {
		cfg := &config.Config{Engine: config.Engine{Type: "bleve"}}
		cfg.Engine.OpenSearch.ContentAnalysisFile = "content-analysis.json"
		cmd := command.Server(cfg)
		Expect(cmd.RunE(cmd, nil)).To(MatchError("SEARCH_ENGINE_OPEN_SEARCH_CONTENT_ANALYSIS_FILE needs the open-search engine"))
	})
})
