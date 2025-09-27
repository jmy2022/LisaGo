package azure

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type Audio2TextModelLanguageIdentification struct {
	CandidateLocales []string `json:"candidateLocales"`
}

type Audio2TextModelProperties struct {
	WordLevelTimestampsEnabled            bool                                  `json:"wordLevelTimestampsEnabled"`
	DisplayFormWordLevelTimestampsEnabled bool                                  `json:"displayFormWordLevelTimestampsEnabled"`
	DiarizationEnabled                    bool                                  `json:"diarizationEnabled"`
	LanguageIdentification                Audio2TextModelLanguageIdentification `json:"languageIdentification"`
	PunctuationMode                       string                                `json:"punctuationMode"`
	ProfanityFilterMode                   string                                `json:"profanityFilterMode"`
	Channels                              []int                                 `json:"channels,omitempty"`
	TimeToLiveHours                       int                                   `json:"timeToLiveHours,omitempty"`
}

type Audio2TextModel struct {
	DisplayName      string                    `json:"displayName"`
	TimeToLive       string                    `json:"timeToLive"`
	Description      string                    `json:"description"`
	Locale           string                    `json:"locale"`
	ContentUrls      []string                  `json:"contentUrls"`
	Properties       Audio2TextModelProperties `json:"properties"`
	CustomProperties struct {
	} `json:"customProperties"`
}

type Audio2txtCreateResult struct {
	Self  string `json:"self"`
	Links struct {
		Files string `json:"files"`
	} `json:"links"`
	Properties struct {
		DiarizationEnabled                    bool   `json:"diarizationEnabled"`
		WordLevelTimestampsEnabled            bool   `json:"wordLevelTimestampsEnabled"`
		DisplayFormWordLevelTimestampsEnabled bool   `json:"displayFormWordLevelTimestampsEnabled"`
		Channels                              []int  `json:"channels"`
		PunctuationMode                       string `json:"punctuationMode"`
		ProfanityFilterMode                   string `json:"profanityFilterMode"`
		LanguageIdentification                struct {
			CandidateLocales []string `json:"candidateLocales"`
		} `json:"languageIdentification"`
	} `json:"properties"`
	LastActionDateTime time.Time `json:"lastActionDateTime"`
	Status             string    `json:"status"`
	CreatedDateTime    time.Time `json:"createdDateTime"`
	Locale             string    `json:"locale"`
	DisplayName        string    `json:"displayName"`
	Description        string    `json:"description"`
}

func Audio2txtCreate(Locale string, displayName string, description string, url string, audioChannels int) (int, string) {
	// 根据实际声道数量配置Azure请求
	var channels []int
	if audioChannels >= 2 {
		// 如果有2个或更多声道，处理声道0和1
		channels = []int{0, 1}
	} else {
		// 如果只有1个声道，只处理声道0
		channels = []int{0}
	}

	// 构建请求数据
	postData := Audio2TextModel{
		DisplayName: displayName,
		Description: description,
		TimeToLive:  "PT1M", //"PT12H"
		Locale:      Locale, // "en-us"
		ContentUrls: []string{url},
		Properties: Audio2TextModelProperties{
			WordLevelTimestampsEnabled:            true,
			DisplayFormWordLevelTimestampsEnabled: true,
			DiarizationEnabled:                    false,
			PunctuationMode:                       "DictatedAndAutomatic",
			ProfanityFilterMode:                   "None",
			LanguageIdentification: Audio2TextModelLanguageIdentification{
				CandidateLocales: []string{"en-us", "zh-CN"},
			},
			Channels:        channels, // 根据实际声道数量配置
			TimeToLiveHours: 48,       // 设置为48小时（两天）
		},
	}

	log.Printf("Azure转录配置 - 声道数: %d, 处理声道: %v", audioChannels, channels)

	// 序列化请求数据
	newData, err := json.Marshal(postData)
	if err != nil {
		log.Printf("Azure API请求数据序列化失败: %v", err)
		return 500, fmt.Sprintf("请求数据序列化失败: %v", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", "https://eastasia.api.cognitive.microsoft.com/speechtotext/v3.2/transcriptions", bytes.NewBuffer(newData))
	if err != nil {
		log.Printf("Azure API请求创建失败: %v", err)
		return 500, fmt.Sprintf("请求创建失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	req.Header.Add("Ocp-Apim-Subscription-Key", "be95c2216c1548c49760a88a222f485c")

	// 发送请求
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Azure API请求发送失败: %v", err)
		return 500, fmt.Sprintf("请求发送失败: %v", err)
	}
	defer res.Body.Close()

	// 读取响应体
	data, err := io.ReadAll(res.Body)
	if err != nil {
		log.Printf("Azure API响应读取失败: %v", err)
		return 500, fmt.Sprintf("响应读取失败: %v", err)
	}

	// 记录请求和响应信息
	log.Printf("Azure API调用 - 状态码: %d, 响应长度: %d bytes", res.StatusCode, len(data))
	if res.StatusCode != 201 {
		log.Printf("Azure API错误响应: %s", string(data))
	}

	return res.StatusCode, string(data)
}

// AzureError 定义Azure错误类型
type AzureError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details []struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"details"`
}

// ParseAzureError 解析Azure API错误响应
func ParseAzureError(responseBody string) *AzureError {
	var azureErr AzureError
	if err := json.Unmarshal([]byte(responseBody), &azureErr); err != nil {
		// 如果不是标准Azure错误格式，返回通用错误
		return &AzureError{
			Code:    "UnknownError",
			Message: responseBody,
		}
	}
	return &azureErr
}

// GetAzureErrorMessage 获取格式化的Azure错误信息
func GetAzureErrorMessage(statusCode int, responseBody string) string {
	if statusCode == 200 || statusCode == 201 {
		return ""
	}

	azureErr := ParseAzureError(responseBody)
	if azureErr.Code != "" {
		// 尝试获取本地化的错误描述
		localizedMsg := GetErrorDescription(azureErr.Code)
		if localizedMsg != "未知错误" {
			return fmt.Sprintf("Azure错误 [%s]: %s", azureErr.Code, localizedMsg)
		}
		return fmt.Sprintf("Azure错误 [%s]: %s", azureErr.Code, azureErr.Message)
	}

	// 根据HTTP状态码提供通用错误信息
	switch statusCode {
	case 400:
		return "Azure请求参数错误"
	case 401:
		return "Azure API密钥无效或已过期"
	case 403:
		return "Azure访问被拒绝"
	case 404:
		return "Azure资源不存在"
	case 429:
		return "Azure请求频率过高，请稍后重试"
	case 500:
		return "Azure服务内部错误"
	case 503:
		return "Azure服务暂时不可用"
	default:
		return fmt.Sprintf("Azure API错误 (HTTP %d): %s", statusCode, responseBody)
	}
}

type ResultAudio2txtStateState struct {
	Self  string `json:"self"`
	Links struct {
		Files string `json:"files"`
	} `json:"links"`
	Properties struct {
		DiarizationEnabled                    bool   `json:"diarizationEnabled"`
		WordLevelTimestampsEnabled            bool   `json:"wordLevelTimestampsEnabled"`
		DisplayFormWordLevelTimestampsEnabled bool   `json:"displayFormWordLevelTimestampsEnabled"`
		Channels                              []int  `json:"channels"`
		PunctuationMode                       string `json:"punctuationMode"`
		ProfanityFilterMode                   string `json:"profanityFilterMode"`
		Duration                              string `json:"duration"`
		LanguageIdentification                struct {
			CandidateLocales []string `json:"candidateLocales"`
		} `json:"languageIdentification"`
	} `json:"properties"`
	LastActionDateTime time.Time `json:"lastActionDateTime"`
	Status             string    `json:"status"`
	CreatedDateTime    time.Time `json:"createdDateTime"`
	Locale             string    `json:"locale"`
	DisplayName        string    `json:"displayName"`
	Description        string    `json:"description"`
}

// 获取听录状态  Succeeded
// curl -v -X GET "https://YourServiceRegion.api.cognitive.microsoft.com/speechtotext/v3.1/transcriptions/YourTranscriptionId" -H "Ocp-Apim-Subscription-Key: YourSubscriptionKey"
func Audio2txtState(url string) (int, *ResultAudio2txtStateState) {
	// 创建HTTP请求
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Printf("Azure状态查询请求创建失败: %v", err)
		return 500, nil
	}

	// 设置请求头
	req.Header.Add("Ocp-Apim-Subscription-Key", "be95c2216c1548c49760a88a222f485c")

	// 发送请求
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Azure状态查询请求发送失败: %v", err)
		return 500, nil
	}
	defer res.Body.Close()

	// 读取响应体
	data, err := io.ReadAll(res.Body)
	if err != nil {
		log.Printf("Azure状态查询响应读取失败: %v", err)
		return 500, nil
	}

	// 记录请求和响应信息
	log.Printf("Azure状态查询 - URL: %s, 状态码: %d, 响应长度: %d bytes", url, res.StatusCode, len(data))
	if res.StatusCode != 200 {
		log.Printf("Azure状态查询错误响应: %s", string(data))
		return res.StatusCode, nil
	}

	// 解析响应数据
	var t ResultAudio2txtStateState
	if err := json.Unmarshal(data, &t); err != nil {
		log.Printf("Azure状态查询响应解析失败: %v, 响应内容: %s", err, string(data))
		return 500, nil
	}
	log.Printf(res.Status)
	log.Println(t.Status)
	return 200, &t

}

type ResultAudio2txtResult struct {
	Values []struct {
		Self       string `json:"self"`
		Name       string `json:"name"`
		Kind       string `json:"kind"`
		Properties struct {
			Size int `json:"size"`
		} `json:"properties"`
		CreatedDateTime time.Time `json:"createdDateTime"`
		Links           struct {
			ContentUrl string `json:"contentUrl"`
		} `json:"links"`
	} `json:"values"`
}

func GetString(url string) (int, string) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Println(err)
	}
	//req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	req.Header.Add("Ocp-Apim-Subscription-Key", "be95c2216c1548c49760a88a222f485c")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Println(err)
	}
	defer res.Body.Close()
	//log.Printf(res.Status)
	//body, _ := io.ReadAll(res.Body)
	//fmt.Println("response Body:", string(body))

	//if err != nil {
	//	log.Println(err)
	//}
	// 读取请求体
	data, err := io.ReadAll(res.Body)
	//fmt.Println("response Body:", string(data))
	return 200, string(data)

}

func GetAzureSentence(url string, taskID string) (string, string) {
	// 获取任务状态
	statusCode, responseBody := GetString(url)
	if statusCode != 200 {
		log.Printf("获取Azure任务状态失败: %d", statusCode)
		return "Failed_GetStatus", ""
	}

	// 不再保存到本地文件，直接处理数据

	// 解析任务状态
	var result Audio2txtCreateResult
	if err := json.Unmarshal([]byte(responseBody), &result); err != nil {
		log.Printf("解析Azure任务状态失败: %v", err)
		return "Failed_ParseStatus", ""
	}

	// 检查任务是否完成
	if result.Status != "Succeeded" {
		log.Printf("Azure任务状态: %s", result.Status)
		return result.Status, ""
	}

	// 获取结果文件列表
	statusCode, filesResponse := GetString(result.Links.Files)
	if statusCode != 200 {
		log.Printf("获取Azure结果文件列表失败: %d", statusCode)
		return "Failed_GetFiles", ""
	}

	// 不再保存到本地文件，直接处理数据

	// 解析文件列表
	var fileList ResultAudio2txtResult
	if err := json.Unmarshal([]byte(filesResponse), &fileList); err != nil {
		log.Printf("解析Azure文件列表失败: %v", err)
		return "Failed_ParseFiles", ""
	}

	// 查找转录结果文件
	for _, file := range fileList.Values {
		if file.Kind == "Transcription" {
			// 获取转录内容
			statusCode, content := GetString(file.Links.ContentUrl)
			if statusCode == 200 {
				log.Printf("成功获取Azure转录内容")

				// 不再保存到本地文件，直接返回内容

				return "Succeeded", content
			} else {
				log.Printf("获取Azure转录内容失败: %d", statusCode)
			}
		}
	}

	log.Printf("未找到Azure转录结果文件")
	return "Failed_NoTranscription", ""
}

// saveAzureContentToFile 函数已移除，不再需要保存到本地文件
