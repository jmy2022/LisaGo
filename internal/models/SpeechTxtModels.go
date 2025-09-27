package models

import (
	"time"
)

type SpeechTxt struct {
	Source               string    `json:"source"`
	Timestamp            time.Time `json:"timestamp"`
	DurationInTicks      int       `json:"durationInTicks"`
	DurationMilliseconds int       `json:"durationMilliseconds"`
	Duration             string    `json:"duration"`

	CombinedRecognizedPhrases []struct {
		Channel   int    `json:"channel"`
		Lexical   string `json:"lexical"`
		Itn       string `json:"itn"`
		MaskedITN string `json:"maskedITN"`
		Display   string `json:"display"`
	} `json:"combinedRecognizedPhrases"`

	RecognizedPhrases []struct {
		RecognitionStatus    string  `json:"recognitionStatus"`
		Channel              int     `json:"channel"`
		Offset               string  `json:"offset"`
		Duration             string  `json:"duration"`
		OffsetInTicks        float64 `json:"offsetInTicks"`
		DurationInTicks      float64 `json:"durationInTicks"`
		DurationMilliseconds int     `json:"durationMilliseconds"`
		OffsetMilliseconds   int     `json:"offsetMilliseconds"`
		NBest                []struct {
			Confidence float64 `json:"confidence"`
			Lexical    string  `json:"lexical"`
			Itn        string  `json:"itn"`
			MaskedITN  string  `json:"maskedITN"`
			Display    string  `json:"display"`
			Words      []struct {
				Word                 string  `json:"word"`
				Offset               string  `json:"offset"`
				Duration             string  `json:"duration"`
				OffsetInTicks        float64 `json:"offsetInTicks"`
				DurationInTicks      float64 `json:"durationInTicks"`
				DurationMilliseconds int     `json:"durationMilliseconds"`
				OffsetMilliseconds   int     `json:"offsetMilliseconds"`
				Confidence           float64 `json:"confidence"`
			} `json:"words"`
			DisplayWords []struct {
				DisplayText          string  `json:"displayText"`
				Offset               string  `json:"offset"`
				Duration             string  `json:"duration"`
				OffsetInTicks        float64 `json:"offsetInTicks"`
				DurationInTicks      float64 `json:"durationInTicks"`
				DurationMilliseconds int     `json:"durationMilliseconds"`
				OffsetMilliseconds   int     `json:"offsetMilliseconds"`
			} `json:"displayWords"`
		} `json:"nBest"`
		Locale string `json:"locale"`
	} `json:"recognizedPhrases"`
}
