package azure

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
)

type Word struct {
	Word            string  `json:"word"`
	Offset          string  `json:"offset"`
	Duration        string  `json:"duration"`
	OffsetInTicks   float64 `json:"offsetInTicks"`
	DurationInTicks float64 `json:"durationInTicks"`
	DurationMs      int     `json:"durationMilliseconds"`
	OffsetMs        int     `json:"offsetMilliseconds"`
	Confidence      float64 `json:"confidence"`
}

type NBest struct {
	Confidence float64 `json:"confidence"`
	Lexical    string  `json:"lexical"`
	Display    string  `json:"display"`
	Words      []Word  `json:"words"`
}

type RecognizedPhrase struct {
	RecognitionStatus string  `json:"recognitionStatus"`
	Channel           int     `json:"channel"`
	Offset            string  `json:"offset"`
	Duration          string  `json:"duration"`
	OffsetInTicks     float64 `json:"offsetInTicks"`
	DurationInTicks   float64 `json:"durationInTicks"`
	DurationMs        int     `json:"durationMilliseconds"`
	OffsetMs          int     `json:"offsetMilliseconds"`
	NBest             []NBest `json:"nBest"`
	Locale            string  `json:"locale"`
}

type Result struct {
	Source                    string             `json:"source"`
	Timestamp                 string             `json:"timestamp"`
	DurationInTicks           float64            `json:"durationInTicks"`
	DurationMilliseconds      int                `json:"durationMilliseconds"`
	Duration                  string             `json:"duration"`
	CombinedRecognizedPhrases []interface{}      `json:"combinedRecognizedPhrases"`
	RecognizedPhrases         []RecognizedPhrase `json:"recognizedPhrases"`
}

func main() {

	data, err := ioutil.ReadFile("../../test.json")
	if err != nil {
		panic(err)
	}

	var result Result
	if err := json.Unmarshal(data, &result); err != nil {
		panic(err)
	}

	for i, phrase := range result.RecognizedPhrases {
		fmt.Printf("句子%d（%s - %s）:\n", i+1, phrase.Offset, phrase.Duration)
		if len(phrase.NBest) > 0 {
			fmt.Printf("  文本: %s\n", phrase.NBest[0].Display)
			for _, word := range phrase.NBest[0].Words {
				fmt.Printf("    词: %-15s 开始: %-8s 时长: %-8s 置信度: %.2f\n", word.Word, word.Offset, word.Duration, word.Confidence)
			}
		}
		fmt.Println()
	}
}

/**
好的！你需要一个**解析上述 Azure 语音识别 JSON 文件**的 Go 工具，提取关键信息（如整段文本、分词、时间戳、置信度等）。

下面是一个简单的 Go 命令行工具示例，可以解析你上传的 JSON 文件，输出每句话的内容、每个词的时间戳和置信度等。

---

### 1. 结构体定义

根据你的 JSON 结构，定义如下 Go 结构体：

```go
package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
)

type Word struct {
	Word              string  `json:"word"`
	Offset            string  `json:"offset"`
	Duration          string  `json:"duration"`
	OffsetInTicks     float64 `json:"offsetInTicks"`
	DurationInTicks   float64 `json:"durationInTicks"`
	DurationMs        int     `json:"durationMilliseconds"`
	OffsetMs          int     `json:"offsetMilliseconds"`
	Confidence        float64 `json:"confidence"`
}

type NBest struct {
	Confidence float64 `json:"confidence"`
	Lexical    string  `json:"lexical"`
	Display    string  `json:"display"`
	Words      []Word  `json:"words"`
}

type RecognizedPhrase struct {
	RecognitionStatus string   `json:"recognitionStatus"`
	Channel           int      `json:"channel"`
	Offset            string   `json:"offset"`
	Duration          string   `json:"duration"`
	OffsetInTicks     float64  `json:"offsetInTicks"`
	DurationInTicks   float64  `json:"durationInTicks"`
	DurationMs        int      `json:"durationMilliseconds"`
	OffsetMs          int      `json:"offsetMilliseconds"`
	NBest             []NBest  `json:"nBest"`
	Locale            string   `json:"locale"`
}

type Result struct {
	Source                string             `json:"source"`
	Timestamp             string             `json:"timestamp"`
	DurationInTicks       float64            `json:"durationInTicks"`
	DurationMilliseconds  int                `json:"durationMilliseconds"`
	Duration              string             `json:"duration"`
	CombinedRecognizedPhrases []interface{}  `json:"combinedRecognizedPhrases"`
	RecognizedPhrases     []RecognizedPhrase `json:"recognizedPhrases"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: go run main.go <json文件路径>")
		return
	}
	file := os.Args[1]
	data, err := ioutil.ReadFile(file)
	if err != nil {
		panic(err)
	}

	var result Result
	if err := json.Unmarshal(data, &result); err != nil {
		panic(err)
	}

	for i, phrase := range result.RecognizedPhrases {
		fmt.Printf("句子%d（%s - %s）:\n", i+1, phrase.Offset, phrase.Duration)
		if len(phrase.NBest) > 0 {
			fmt.Printf("  文本: %s\n", phrase.NBest[0].Display)
			for _, word := range phrase.NBest[0].Words {
				fmt.Printf("    词: %-15s 开始: %-8s 时长: %-8s 置信度: %.2f\n", word.Word, word.Offset, word.Duration, word.Confidence)
			}
		}
		fmt.Println()
	}
}
```

---

### 2. 使用方法

1. 将上面代码保存为 `parse_azure_json.go`
2. 运行：
   ```sh
   go run parse_azure_json.go test.json
   ```
3. 输出示例（每句话和每个词的时间戳、置信度等）

---

### 3. 可扩展

- 你可以根据需要，输出所有 `displayWords`、`lexical`、`confidence`、`offsetMilliseconds` 等字段。
- 也可以将结果导出为 CSV、TXT 等格式。

---

如需其它格式输出或更详细的字段提取，请告知！
*/
