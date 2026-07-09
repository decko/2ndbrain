package enrich

import "fmt"

type ExtractionResult struct {
	Title    string
	Text     string
	Language string
	Words    int
	Strategy string
}

func Extract(rawURL string) (*ExtractionResult, error) {
	strategy := DetectStrategy(rawURL)

	switch strategy {
	case "youtube":
		return ExtractYouTube(rawURL)
	case "arxiv":
		return ExtractArxiv(rawURL)
	case "web":
		return ExtractWeb(rawURL)
	default:
		return nil, fmt.Errorf("unknown strategy: %s", strategy)
	}
}
