// ========================================
// 视频播放器脚本 v2.6 - 修复单词时间偏移问题
// 加载时间: 2024-12-19
// 修复: 单词offset是绝对时间,需要转换为相对时间
// ========================================
// 控制台调试开关 - 设置为false可以关闭大部分调试日志
const DEBUG_MODE = false;
console.log('🎬 视频播放器脚本 v2.6 加载成功 - 修复单词时间偏移!');

// 全局变量 - 简化为只显示当前播放的句子
let currentSentenceIndex = 0;
let currentWordIndex = 0;
let channelText = null; // 单个声道文本数据
let allKeywords = new Map(); // 存储所有关键词及其出现次数
let currentSentenceKeywords = []; // 当前句子的关键词
let currentActiveKeyword = null; // 当前激活的关键词
let keywordDetailTimeout = null; // 关键词详情显示定时器
let serverKeywords = []; // 服务端提供的关键词数据
let retryCount = 0; // 重试计数器
let maxRetries = 3; // 最大重试次数

// 全局错误处理 - 捕获429错误
window.addEventListener('error', function(e) {
    if (e.message && e.message.includes('429')) {
        console.warn('检测到429错误（请求过多），建议等待后重试');
        // 可以在这里显示用户友好的提示
    }
});

document.addEventListener('DOMContentLoaded', function() {
    if (DEBUG_MODE) console.log('=== 视频播放器初始化开始 (v2.6) ===');
    
    const videoPlayer = document.getElementById('videoPlayer');
    
    // 初始化视频渲染参数
    initializeVideoSettings();
    
    // 获取句子元素
    window.sentenceItems = document.querySelectorAll('.sentence-item');
    if (DEBUG_MODE) console.log('Found sentence items:', window.sentenceItems.length);
    
    // 对句子元素按时间排序
    window.sentenceItems = Array.from(window.sentenceItems).sort((a, b) => {
        const timeA = parseFloat(a.dataset.startTime) / 1000;
        const timeB = parseFloat(b.dataset.startTime) / 1000;
        return timeA - timeB;
    });
    if (DEBUG_MODE) console.log('✅ 句子元素已按时间排序 (v2.6)');
    
    // 初始化显示 - 显示第一句
    currentSentenceIndex = 0;
    currentWordIndex = 0;
    
    // 初始化声道数据
    initializeChannelData();
    
    // 初始化关键词数据
    initializeKeywordsFromServer();
    
    // 初始化句子显示
    updateCurrentSentence();
    updateWordHighlight();
    updateKeywordPanel();
    
    if (DEBUG_MODE) console.log('=== 初始化完成 ===\n');

    // 视频播放状态更新 - 添加节流控制
    let lastUpdateTime = 0;
    const UPDATE_INTERVAL = 500; // 每500ms更新一次，避免过于频繁导致429错误
    
    videoPlayer.addEventListener('timeupdate', function() {
        const now = Date.now();
        if (now - lastUpdateTime < UPDATE_INTERVAL) {
            return; // 跳过过于频繁的更新
        }
        lastUpdateTime = now;
        
        const currentTime = this.currentTime;
        updateSentenceByTime(currentTime);
        updateWordByTime(currentTime);
    });

    // 视频播放事件
    videoPlayer.addEventListener('play', function() {
        if (DEBUG_MODE) console.log('视频开始播放');
    });

    videoPlayer.addEventListener('pause', function() {
        if (DEBUG_MODE) console.log('视频暂停');
    });

    // 视频错误处理
    videoPlayer.addEventListener('error', function(e) {
        console.error('视频播放错误:', e);
        const error = this.error;
        if (error) {
            console.error('错误代码:', error.code);
            console.error('错误消息:', error.message);
            
            // 显示错误覆盖层
            showVideoErrorOverlay();
            
            // 根据错误代码提供具体的处理建议
            switch(error.code) {
                case 1:
                    console.warn('视频加载被中止');
                    break;
                case 2:
                    console.warn('网络错误，可能是服务器返回429错误（请求过多）');
                    console.warn('建议：等待几秒钟后重试，或刷新页面');
                    
                    // 对于429错误，自动重试
                    if (retryCount < maxRetries) {
                        console.log('检测到429错误，将在5秒后自动重试...');
                        setTimeout(() => {
                            retryVideo();
                        }, 5000);
                    }
                    break;
                case 3:
                    console.warn('视频解码错误');
                    break;
                case 4:
                    console.warn('视频格式不支持或文件损坏');
                    break;
                default:
                    console.warn('未知视频错误');
            }
        }
    });

    // 视频加载事件
    videoPlayer.addEventListener('loadstart', function() {
        if (DEBUG_MODE) console.log('开始加载视频');
    });

    videoPlayer.addEventListener('canplay', function() {
        if (DEBUG_MODE) console.log('视频可以开始播放');
        // 视频可以播放时隐藏错误覆盖层
        hideVideoErrorOverlay();
        // 重置重试计数器
        retryCount = 0;
    });

    videoPlayer.addEventListener('waiting', function() {
        if (DEBUG_MODE) console.log('视频缓冲中...');
    });

    // 绑定按钮事件 - 安全地添加事件监听器
    const playSentenceBtn = document.getElementById('playSentenceBtn');
    if (playSentenceBtn) {
        playSentenceBtn.addEventListener('click', playCurrentSentence);
    }
    
    const pauseVideoBtn = document.getElementById('pauseVideoBtn');
    if (pauseVideoBtn) {
        pauseVideoBtn.addEventListener('click', pauseVideo);
    }
    
    const prevSentenceBtn = document.getElementById('prevSentenceBtn');
    if (prevSentenceBtn) {
        prevSentenceBtn.addEventListener('click', previousSentence);
    }
    
    const nextSentenceBtn = document.getElementById('nextSentenceBtn');
    if (nextSentenceBtn) {
        nextSentenceBtn.addEventListener('click', nextSentence);
    }
    
    // 绑定视频重试按钮
    const retryVideoBtn = document.getElementById('retryVideoBtn');
    if (retryVideoBtn) {
        retryVideoBtn.addEventListener('click', retryVideo);
    }
    
    // 移除关键词点击事件交互

    // 注入简化的样式
    const style = document.createElement('style');
    style.textContent = `
        .active-word {
            background-color: #3b82f6 !important;
            color: white !important;
            animation: wordPulse 0.5s ease-in-out;
        }
        
        @keyframes wordPulse {
            0% { transform: scale(1); }
            50% { transform: scale(1.05); }
            100% { transform: scale(1); }
        }
        
        .word-item {
            display: inline-block;
            transition: all 0.2s ease;
        }
        
        /* 关键词面板样式 */
        .keyword-badge {
            animation: keywordFadeIn 0.3s ease-in-out;
            cursor: pointer;
            transition: all 0.2s ease;
        }
        
        .keyword-badge:hover {
            transform: scale(1.05);
            box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
        }
        
        @keyframes keywordFadeIn {
            from {
                opacity: 0;
                transform: translateY(-10px);
            }
            to {
                opacity: 1;
                transform: translateY(0);
            }
        }
        
        /* 关键词列表项样式 */
        .keyword-list-item {
            transition: all 0.2s ease;
        }
        
        .keyword-list-item:hover {
            background-color: #f3f4f6 !important;
            transform: translateX(2px);
        }
        
        /* 统计数字动画 */
        .stat-value {
            transition: all 0.3s ease;
        }
        
        .stat-value.updated {
            animation: numberUpdate 0.5s ease-in-out;
        }
        
        @keyframes numberUpdate {
            0% { transform: scale(1); }
            50% { transform: scale(1.1); color: #3b82f6; }
            100% { transform: scale(1); }
        }
        
        /* 关键词详情样式 */
        .keyword-detail-content {
            animation: keywordDetailFadeIn 0.5s ease-in-out;
        }
        
        .keyword-detail-active {
            background: linear-gradient(135deg, #e0f2fe 0%, #f0f9ff 100%) !important;
            border-color: #3b82f6 !important;
            box-shadow: 0 4px 12px rgba(59, 130, 246, 0.15);
        }
        
        @keyframes keywordDetailFadeIn {
            from {
                opacity: 0;
                transform: translateY(-10px) scale(0.95);
            }
            to {
                opacity: 1;
                transform: translateY(0) scale(1);
            }
        }
        
        /* 关键词详情内容样式 */
        .keyword-detail-content h5 {
            background: linear-gradient(135deg, #3b82f6, #1d4ed8);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            background-clip: text;
        }
        
        .keyword-detail-content .badge {
            animation: badgePulse 2s infinite;
        }
        
        @keyframes badgePulse {
            0%, 100% { transform: scale(1); }
            50% { transform: scale(1.05); }
        }
    `;
    document.head.appendChild(style);
});

// 显示视频错误覆盖层
function showVideoErrorOverlay() {
    const overlay = document.getElementById('errorOverlay');
    if (overlay) {
        overlay.classList.remove('hidden');
        updateRetryInfo();
    }
}

// 隐藏视频错误覆盖层
function hideVideoErrorOverlay() {
    const overlay = document.getElementById('errorOverlay');
    if (overlay) {
        overlay.classList.add('hidden');
    }
}

// 更新重试信息
function updateRetryInfo() {
    const retryInfoElement = document.getElementById('retryInfo');
    if (retryInfoElement) {
        if (retryCount < maxRetries) {
            retryInfoElement.textContent = `系统将自动重试... (${retryCount}/${maxRetries})`;
        } else {
            retryInfoElement.textContent = '已达到最大重试次数，请手动刷新页面';
        }
    }
}

// 重试视频加载
function retryVideo() {
    if (retryCount >= maxRetries) {
        console.error('已达到最大重试次数，请手动刷新页面');
        alert('视频加载失败次数过多，请刷新页面重试');
        return;
    }
    
    retryCount++;
    console.log(`重试视频加载 (第${retryCount}次)`);
    updateRetryInfo(); // 更新重试信息显示
    
    const videoPlayer = document.getElementById('videoPlayer');
    if (videoPlayer) {
        // 等待一段时间再重试，避免429错误
        const waitTime = retryCount * 2000; // 递增等待时间
        console.log(`等待 ${waitTime/1000} 秒后重试...`);
        
        setTimeout(() => {
            console.log('开始重新加载视频');
            // 隐藏错误覆盖层
            hideVideoErrorOverlay();
            
            // 重新加载视频
            videoPlayer.load();
            
            // 尝试播放
            videoPlayer.play().catch(error => {
                console.warn('自动播放失败:', error);
                // 如果自动播放失败，不显示错误覆盖层，让用户手动点击播放
            });
        }, waitTime);
    }
}

// 移除所有提示框相关函数

// 获取声道句子数据，按时间排序
function getAllSentences() {
    let allSentences = [];
    if (channelText && channelText.Sentences) {
        allSentences = channelText.Sentences.map(sentence => ({
            id: sentence.ID,
            text: sentence.Display || '',
            chinese: sentence.Chinese || '',
            startTime: sentence.Offset / 1000, // 转换为秒
            endTime: (sentence.Offset + sentence.Duration) / 1000, // 转换为秒
            words: sentence.MyWords ? sentence.MyWords.map(word => ({
                text: word.DisplayText,
                start: word.Offset / 1000, // 转换为秒
                end: (word.Offset + word.Duration) / 1000, // 转换为秒
                keyword: word.Keyword || false,
                confidence: word.Confidence || 0,
                counter: word.Counter || 0
            })) : []
        }));
    }
    // 按开始时间排序
    return allSentences.sort((a, b) => a.startTime - b.startTime);
}

// 根据时间更新当前句子
function updateSentenceByTime(currentTime) {
    const sentenceElements = window.sentenceItems || document.querySelectorAll('.sentence-item');
    
    if (sentenceElements.length === 0) {
        if (DEBUG_MODE) console.log('没有找到句子元素');
        return;
    }
    
    let foundSentence = false;
    
    for (let i = 0; i < sentenceElements.length; i++) {
        const item = sentenceElements[i];
        const startTime = parseFloat(item.dataset.startTime) / 1000; // 转换为秒
        const endTime = parseFloat(item.dataset.endTime) / 1000; // 转换为秒
        
        // 调整时间范围判断，确保字幕能正确切换
        if (currentTime >= startTime && currentTime <= endTime) {
            if (currentSentenceIndex !== i) {
                if (DEBUG_MODE) console.log(`切换到句子 ${i}, 时间: ${currentTime.toFixed(2)}s`);
                currentSentenceIndex = i;
                updateCurrentSentence();
                updateKeywordPanel(); // 更新关键词面板
                // 立即更新单词高亮
                updateWordByTime(currentTime);
            }
            foundSentence = true;
            break;
        }
    }
    
    // 如果没有找到匹配的句子，尝试找到最接近的句子
    if (!foundSentence) {
        let closestIndex = -1;
        let minDistance = Infinity;
        
        for (let i = 0; i < sentenceElements.length; i++) {
            const item = sentenceElements[i];
            const startTime = parseFloat(item.dataset.startTime) / 1000;
            const endTime = parseFloat(item.dataset.endTime) / 1000;
            
            // 计算当前时间与句子时间范围的距离
            let distance;
            if (currentTime < startTime) {
                distance = startTime - currentTime;
            } else if (currentTime > endTime) {
                distance = currentTime - endTime;
            } else {
                distance = 0; // 在范围内
            }
            
            if (distance < minDistance) {
                minDistance = distance;
                closestIndex = i;
            }
        }
        
        if (closestIndex !== -1 && closestIndex !== currentSentenceIndex) {
            if (DEBUG_MODE) console.log(`切换到最接近的句子 ${closestIndex}, 距离: ${minDistance.toFixed(2)}s`);
            currentSentenceIndex = closestIndex;
            updateCurrentSentence();
            updateKeywordPanel();
            // 立即更新单词高亮
            updateWordByTime(currentTime);
        }
    }
}

// 根据时间更新当前单词
function updateWordByTime(currentTime) {
    const currentSentenceElement = document.getElementById('currentSentence');
    if (!currentSentenceElement) {
        if (DEBUG_MODE) console.log('❌ 未找到当前句子元素，跳过单词高亮');
        return;
    }
    
    const sentenceStartTime = parseFloat(currentSentenceElement.dataset.startTime) / 1000; // 转换为秒
    const relativeTime = currentTime - sentenceStartTime;
    
    const wordItems = currentSentenceElement.querySelectorAll('.word-item');
    
    // 清除所有单词高亮
    wordItems.forEach(wordItem => {
        wordItem.classList.remove('active-word');
    });
    
    // 高亮当前时间的单词
    let foundActiveWord = false;
    for (let i = 0; i < wordItems.length; i++) {
        const wordItem = wordItems[i];
        const wordAbsoluteOffset = parseFloat(wordItem.dataset.offset) / 1000; // 绝对时间（相对于视频开始）
        const wordDuration = parseFloat(wordItem.dataset.duration) / 1000; // 持续时间
        const wordRelativeOffset = wordAbsoluteOffset - sentenceStartTime; // 转换为相对于句子开始的时间
        const wordRelativeEnd = wordRelativeOffset + wordDuration; // 相对结束时间
        
        if (relativeTime >= wordRelativeOffset && relativeTime <= wordRelativeEnd) {
            // 高亮当前单词
            wordItem.classList.add('active-word');
            foundActiveWord = true;
            
            if (currentWordIndex !== i) {
                currentWordIndex = i;
                
                // 检查是否是关键词，如果是则显示详情
                const isKeyword = wordItem.dataset.keyword === 'true';
                const wordText = wordItem.textContent.trim();
                
                if (isKeyword && wordText) {
                    if (DEBUG_MODE) console.log('显示关键词详情:', wordText);
                    showKeywordDetail(wordText, wordItem);
                } else {
                    hideKeywordDetail();
                }
            }
            break;
        }
    }
    
    // 如果没找到匹配的单词，尝试找到最接近的单词
    if (!foundActiveWord) {
        let closestWordIndex = -1;
        let minDistance = Infinity;
        
        for (let i = 0; i < wordItems.length; i++) {
            const wordItem = wordItems[i];
            const wordAbsoluteOffset = parseFloat(wordItem.dataset.offset) / 1000;
            const wordDuration = parseFloat(wordItem.dataset.duration) / 1000;
            const wordRelativeOffset = wordAbsoluteOffset - sentenceStartTime; // 转换为相对时间
            const wordRelativeEnd = wordRelativeOffset + wordDuration;
            
            let distance;
            if (relativeTime < wordRelativeOffset) {
                distance = wordRelativeOffset - relativeTime;
            } else if (relativeTime > wordRelativeEnd) {
                distance = relativeTime - wordRelativeEnd;
            } else {
                distance = 0; // 在范围内
            }
            
            if (distance < minDistance) {
                minDistance = distance;
                closestWordIndex = i;
            }
        }
        
        if (closestWordIndex !== -1) {
            const closestWord = wordItems[closestWordIndex];
            closestWord.classList.add('active-word');
            currentWordIndex = closestWordIndex;
        }
    }
}

// 更新当前句子显示 - 只显示1个句子：当前句子
function updateCurrentSentence() {
    const sentenceElements = window.sentenceItems || document.querySelectorAll('.sentence-item');
    
    if (sentenceElements.length === 0) {
        // 如果没有句子数据，显示默认信息
        const sentenceList = document.getElementById('sentenceList');
        if (sentenceList) {
            sentenceList.innerHTML = '<p class="text-center text-gray-400 italic">暂无句子数据</p>';
        }
        const sentenceIndexElement = document.getElementById('sentenceIndex');
        if (sentenceIndexElement) {
            sentenceIndexElement.textContent = '句子 0/0';
        }
        return;
    }
    
    // 隐藏所有句子并重置样式类
    sentenceElements.forEach(item => {
        item.classList.add('hidden');
        item.classList.remove('show-normal', 'show-current');
        item.removeAttribute('id');
        item.style.display = 'none';
        item.style.visibility = 'hidden';
        item.style.opacity = '0';
    });
    
    // 句子切换时隐藏关键词详情
    hideKeywordDetail();
    
    // 重置单词索引
    currentWordIndex = 0;
    
    // 只显示当前句子
    const currentItem = sentenceElements[currentSentenceIndex];
    if (currentItem) {
        currentItem.classList.remove('hidden');
        currentItem.classList.add('show-current');
        currentItem.id = 'currentSentence';
        currentItem.style.display = 'block';
        currentItem.style.visibility = 'visible';
        currentItem.style.opacity = '1';
        
        // 更新时间范围和索引
        const startTime = parseFloat(currentItem.dataset.startTime) / 1000;
        const endTime = parseFloat(currentItem.dataset.endTime) / 1000;
        
        // 安全地更新元素
        const currentTimeRangeElement = document.getElementById('currentTimeRange');
        if (currentTimeRangeElement) {
            currentTimeRangeElement.textContent = 
                `${formatTime(startTime)} - ${formatTime(endTime)}`;
        }
        
        const sentenceIndexElement = document.getElementById('sentenceIndex');
        if (sentenceIndexElement) {
            sentenceIndexElement.textContent = 
                `句子 ${currentSentenceIndex + 1}/${sentenceElements.length}`;
        }
        
        // 滚动到当前句子，使其居中
        currentItem.scrollIntoView({ behavior: 'smooth', block: 'center' });
    }
}


// 更新单词高亮显示 - 只针对当前句子的单词
function updateWordHighlight() {
    // 先清除所有高亮（全局，以防多句）
    document.querySelectorAll('.word-item').forEach(item => {
        item.classList.remove('active-word');
    });

    // 只高亮当前句子的当前单词
    const currentSentenceElement = document.getElementById('currentSentence');
    if (currentSentenceElement) {
        const wordItems = currentSentenceElement.querySelectorAll('.word-item');
        if (wordItems[currentWordIndex]) {
            wordItems[currentWordIndex].classList.add('active-word');
        }
    }
}

// 播放当前句子
function playCurrentSentence() {
    const currentSentenceElement = document.getElementById('currentSentence');
    if (currentSentenceElement) {
        const startTime = parseFloat(currentSentenceElement.dataset.startTime) / 1000; // 转换为秒
        const videoPlayer = document.getElementById('videoPlayer');
        videoPlayer.currentTime = startTime;
        videoPlayer.play();
    }
}

// 暂停视频
function pauseVideo() {
    const videoPlayer = document.getElementById('videoPlayer');
    videoPlayer.pause();
}

// 上一句
function previousSentence() {
    const sentenceElements = window.sentenceItems || document.querySelectorAll('.sentence-item');
    if (currentSentenceIndex > 0) {
        currentSentenceIndex--;
        currentWordIndex = 0;
        updateCurrentSentence();
        updateWordHighlight();
        updateKeywordPanel(); // 更新关键词面板
    }
}

// 下一句
function nextSentence() {
    const sentenceElements = window.sentenceItems || document.querySelectorAll('.sentence-item');
    if (currentSentenceIndex < sentenceElements.length - 1) {
        currentSentenceIndex++;
        currentWordIndex = 0;
        updateCurrentSentence();
        updateWordHighlight();
        updateKeywordPanel(); // 更新关键词面板
    }
}

// 格式化时间
function formatTime(seconds) {
    const minutes = Math.floor(seconds / 60);
    const secs = Math.floor(seconds % 60);
    return `${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
}

// 声道切换功能
function changeChannel() {
    const channelSelect = document.getElementById('channelSelect');
    const selectedChannel = channelSelect.value;
    
    if (DEBUG_MODE) console.log('切换声道:', selectedChannel);
    
    // 更新URL参数
    updateURLParameter('channel', selectedChannel);
    
    // 立即刷新页面重新渲染
    window.location.reload();
}





// 初始化视频渲染参数
function initializeVideoSettings() {
    // 可以在这里添加其他视频初始化设置
    if (DEBUG_MODE) console.log('视频设置初始化完成');
}

// 更新URL参数
function updateURLParameter(param, value) {
    const url = new URL(window.location);
    url.searchParams.set(param, value);
    window.history.replaceState({}, '', url);
}

// 单词选择功能 - 参考sentence_detail.gohtml
function selectWord(wordId, wordIndex, offset, duration) {
    if (DEBUG_MODE) console.log('选择单词:', wordId, '索引:', wordIndex, '偏移:', offset, '时长:', duration);
    
    // 清除所有单词的高亮
    clearWordHighlights();
    
    // 高亮选中的单词
    const selectedWord = document.querySelector(`[data-word-id="${wordId}"]`);
    if (selectedWord) {
        selectedWord.classList.add('bg-red-500', 'text-white', 'font-bold', 'underline', 'px-1', 'py-0.5', 'rounded');
    }
    
    // 这里可以添加更多单词详情显示逻辑
    // 比如显示单词的释义、音标等信息
    showWordDetails(wordId, wordIndex, offset, duration);
}

// 清除单词高亮
function clearWordHighlights() {
    const wordItems = document.querySelectorAll('.word-item');
    wordItems.forEach(item => {
        item.classList.remove('bg-red-500', 'text-white', 'font-bold', 'underline', 'px-1', 'py-0.5', 'rounded');
    });
}

// 显示单词详情
function showWordDetails(wordId, wordIndex, offset, duration) {
    // 这里可以显示单词的详细信息
    // 比如音标、释义、例句等
    if (DEBUG_MODE) console.log('显示单词详情:', {
        wordId: wordId,
        wordIndex: wordIndex,
        offset: offset,
        duration: duration
    });
    
    // 可以在这里添加一个弹窗或者侧边栏来显示单词详情
    // 参考sentence_detail.gohtml中的单词详情显示逻辑
}

// 初始化声道数据
function initializeChannelData() {
    const channelDataScript = document.getElementById('channel-data');
    if (channelDataScript) {
        try {
            channelText = JSON.parse(channelDataScript.textContent);
            if (DEBUG_MODE) console.log('从服务端获取声道数据:', channelText);
        } catch (error) {
            console.error('解析声道数据失败:', error);
            channelText = null;
        }
    } else {
        if (DEBUG_MODE) console.warn('未找到声道数据');
        channelText = null;
    }
}

// 从服务端初始化关键词数据
function initializeKeywordsFromServer() {
    allKeywords.clear();
    currentSentenceKeywords = [];
    
    // 从服务端获取关键词数据
    const keywordsDataScript = document.getElementById('keywords-data');
    if (keywordsDataScript) {
        try {
            serverKeywords = JSON.parse(keywordsDataScript.textContent);
            
            // 确保serverKeywords是数组
            if (!Array.isArray(serverKeywords)) {
                if (DEBUG_MODE) console.warn('服务端关键词数据不是数组，重置为空数组');
                serverKeywords = [];
            } else {
                // 将服务端数据转换为Map格式
                serverKeywords.forEach(keyword => {
                    if (keyword && keyword.text) {
                        allKeywords.set(keyword.text, keyword.count || 1);
                    }
                });
                
                if (DEBUG_MODE) console.log('关键词数据初始化完成，共', allKeywords.size, '个关键词');
            }
        } catch (error) {
            console.error('解析服务端关键词数据失败:', error);
            serverKeywords = [];
            // 如果服务端数据解析失败，回退到DOM提取方式
            initializeKeywordsFromDOM();
        }
    } else {
        if (DEBUG_MODE) console.warn('未找到服务端关键词数据，使用DOM提取方式');
        initializeKeywordsFromDOM();
    }
}

// 从DOM初始化关键词数据（备用方案）
function initializeKeywordsFromDOM() {
    allKeywords.clear();
    currentSentenceKeywords = [];
    
    // 从DOM中提取所有关键词
    const sentenceElements = window.sentenceItems || document.querySelectorAll('.sentence-item');
    sentenceElements.forEach((sentenceItem, sentenceIndex) => {
        const wordItems = sentenceItem.querySelectorAll('.word-item');
        wordItems.forEach(wordItem => {
            const isKeyword = wordItem.dataset.keyword === 'true';
            const wordText = wordItem.textContent.trim();
            
            if (isKeyword && wordText) {
                // 统计关键词出现次数
                if (allKeywords.has(wordText)) {
                    allKeywords.set(wordText, allKeywords.get(wordText) + 1);
                } else {
                    allKeywords.set(wordText, 1);
                }
            }
        });
    });
    
    if (DEBUG_MODE) console.log('从DOM初始化关键词数据:', allKeywords);
}

// 更新关键词面板
function updateKeywordPanel() {
    // 关键词面板更新功能已简化
}




// 显示关键词详情
function showKeywordDetail(keywordText, wordElement) {
    // 如果已经是当前关键词，不重复显示
    if (currentActiveKeyword === keywordText) {
        return;
    }
    
    currentActiveKeyword = keywordText;
    
    const detailContainer = document.getElementById('currentKeywordDetail');
    if (!detailContainer) {
        if (DEBUG_MODE) console.error('未找到关键词详情容器');
        return;
    }
    
    // 获取关键词的详细信息
    const wordId = wordElement.dataset.wordId;
    const offset = wordElement.dataset.offset;
    const duration = wordElement.dataset.duration;
    const confidence = wordElement.dataset.confidence || 'N/A';
    
    // 获取关键词出现次数
    const keywordCount = allKeywords.get(keywordText) || 0;
    
    // 查找服务端关键词数据中的字典信息
    let dictionaryInfo = null;
    if (serverKeywords.length > 0) {
        const keywordData = serverKeywords.find(k => k.text === keywordText);
        if (keywordData && keywordData.dictionary) {
            dictionaryInfo = keywordData.dictionary;
        }
    }
    
    // 创建关键词详情内容
    const detailContent = `
        <div class="keyword-detail-content">
            <div class="flex items-center justify-between mb-3">
                <h5 class="text-lg font-bold text-blue-800">${keywordText}</h5>
                <span class="badge badge-primary">关键词</span>
            </div>
            
            <div class="space-y-2">
                <div class="flex justify-between items-center">
                    <span class="text-sm text-gray-600">单词ID:</span>
                    <span class="text-sm font-mono">${wordId}</span>
                </div>
                <div class="flex justify-between items-center">
                    <span class="text-sm text-gray-600">开始时间:</span>
                    <span class="text-sm font-mono">${formatTime(parseFloat(offset) / 1000)}</span>
                </div>
                <div class="flex justify-between items-center">
                    <span class="text-sm text-gray-600">持续时间:</span>
                    <span class="text-sm font-mono">${(parseFloat(duration) / 1000).toFixed(2)}秒</span>
                </div>
                <div class="flex justify-between items-center">
                    <span class="text-sm text-gray-600">置信度:</span>
                    <span class="text-sm font-mono">${confidence}</span>
                </div>
                <div class="flex justify-between items-center">
                    <span class="text-sm text-gray-600">出现次数:</span>
                    <span class="text-sm font-mono">${keywordCount}次</span>
                </div>
            </div>
            
            ${dictionaryInfo ? `
            <div class="mt-3 pt-3 border-t border-blue-200">
                <div class="space-y-2">
                    <h6 class="text-sm font-semibold text-gray-700 flex items-center">
                        <i class="fas fa-book mr-2 text-green-600"></i>
                        字典信息
                    </h6>
                    ${dictionaryInfo.phonetic ? `
                    <div class="flex justify-between items-center">
                        <span class="text-sm text-gray-600">音标:</span>
                        <span class="text-sm font-mono text-blue-600">${dictionaryInfo.phonetic}</span>
                    </div>
                    ` : ''}
                    ${dictionaryInfo.pos ? `
                    <div class="flex justify-between items-center">
                        <span class="text-sm text-gray-600">词性:</span>
                        <span class="text-sm font-mono">${dictionaryInfo.pos}</span>
                    </div>
                    ` : ''}
                    ${dictionaryInfo.definition ? `
                    <div class="space-y-1">
                        <span class="text-sm text-gray-600">释义:</span>
                        <div class="text-sm text-gray-800 bg-gray-50 p-2 rounded">
                            ${dictionaryInfo.definition}
                        </div>
                    </div>
                    ` : ''}
                    ${dictionaryInfo.translation ? `
                    <div class="space-y-1">
                        <span class="text-sm text-gray-600">翻译:</span>
                        <div class="text-sm text-gray-800 bg-blue-50 p-2 rounded">
                            ${dictionaryInfo.translation}
                        </div>
                    </div>
                    ` : ''}
                    ${dictionaryInfo.collins > 0 ? `
                    <div class="flex justify-between items-center">
                        <span class="text-sm text-gray-600">Collins星级:</span>
                        <span class="text-sm font-mono text-yellow-600">${'★'.repeat(dictionaryInfo.collins)}</span>
                    </div>
                    ` : ''}
                </div>
            </div>
            ` : `
            <div class="mt-3 pt-3 border-t border-blue-200">
                <div class="text-xs text-gray-500">
                    <i class="fas fa-info-circle mr-1"></i>
                    暂无字典信息
                </div>
            </div>
            `}
            
            <div class="mt-3 pt-3 border-t border-blue-200">
                <div class="flex items-center justify-between">
                    <div class="text-xs text-gray-500">
                        <i class="fas fa-play-circle mr-1 text-green-500"></i>
                        正在播放此关键词...
                    </div>
                    <div class="text-xs text-blue-600">
                        <i class="fas fa-star mr-1"></i>
                        重要词汇
                    </div>
                </div>
            </div>
        </div>
    `;
    
    // 添加淡入动画
    detailContainer.innerHTML = detailContent;
    detailContainer.classList.add('keyword-detail-active');
    
    // 清除之前的定时器
    if (keywordDetailTimeout) {
        clearTimeout(keywordDetailTimeout);
    }
}

// 隐藏关键词详情
function hideKeywordDetail() {
    if (currentActiveKeyword === null) return;
    
    currentActiveKeyword = null;
    
    const detailContainer = document.getElementById('currentKeywordDetail');
    if (!detailContainer) return;
    
    // 显示等待状态
    detailContainer.innerHTML = `
        <div class="text-center text-gray-400 italic">
            <i class="fas fa-info-circle text-2xl mb-2"></i>
            <p>等待关键词播放...</p>
        </div>
    `;
    
    detailContainer.classList.remove('keyword-detail-active');
}



// 添加单词卡片事件监听器
function addWordCardEventListeners(keyword) {
    // 收藏按钮
    const starBtn = document.querySelector('.star-btn');
    if (starBtn) {
        starBtn.addEventListener('click', function() {
            toggleFavorite(keyword);
        });
    }
    
    // 播放按钮
    const playBtn = document.querySelector('.play-btn');
    if (playBtn) {
        playBtn.addEventListener('click', function() {
            playWordAudio(keyword);
        });
    }
}

// 切换收藏状态
function toggleFavorite(keyword) {
    const starBtn = document.querySelector('.star-btn');
    const starIcon = starBtn.querySelector('i');
    
    if (starIcon.classList.contains('fas')) {
        // 取消收藏
        starIcon.classList.remove('fas');
        starIcon.classList.add('far');
        starBtn.style.backgroundColor = '';
        if (DEBUG_MODE) console.log('取消收藏:', keyword.text);
    } else {
        // 添加收藏
        starIcon.classList.remove('far');
        starIcon.classList.add('fas');
        starBtn.style.backgroundColor = '#fef3c7';
        if (DEBUG_MODE) console.log('添加收藏:', keyword.text);
    }
}

// 播放单词音频
function playWordAudio(keyword) {
    const playBtn = document.querySelector('.play-btn');
    const playIcon = playBtn.querySelector('i');
    
    // 播放动画
    playIcon.classList.remove('fa-play');
    playIcon.classList.add('fa-pause');
    playBtn.style.backgroundColor = '#10b981';
    
    if (DEBUG_MODE) console.log('播放单词音频:', keyword.text);
    
    // 模拟播放完成
    setTimeout(() => {
        playIcon.classList.remove('fa-pause');
        playIcon.classList.add('fa-play');
        playBtn.style.backgroundColor = '#3b82f6';
    }, 2000);
}

// 添加CSS样式
const style = document.createElement('style');
style.textContent = `
    /* 单词卡片样式 */
    .word-card-container {
        padding: 20px;
        background: linear-gradient(135deg, #f8fafc 0%, #e2e8f0 100%);
        border-radius: 12px;
        box-shadow: 0 4px 20px rgba(0, 0, 0, 0.1);
        animation: wordCardFadeIn 0.6s ease-out;
    }
    
    @keyframes wordCardFadeIn {
        from {
            opacity: 0;
            transform: translateY(20px) scale(0.95);
        }
        to {
            opacity: 1;
            transform: translateY(0) scale(1);
        }
    }
    
    .word-header {
        border-bottom: 2px solid #e2e8f0;
        padding-bottom: 16px;
        margin-bottom: 20px;
    }
    
    .word-header h2 {
        color: #1a202c;
        text-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
    }
    
    .star-btn, .play-btn {
        transition: all 0.3s ease;
        cursor: pointer;
    }
    
    .star-btn:hover {
        transform: scale(1.1);
        background-color: #fef3c7;
    }
    
    .play-btn:hover {
        transform: scale(1.05);
        box-shadow: 0 4px 12px rgba(59, 130, 246, 0.3);
    }
    
    .playback-info {
        background: rgba(255, 255, 255, 0.8);
        border-radius: 8px;
        padding: 16px;
        border: 1px solid #e2e8f0;
    }
    
    .info-item {
        display: flex;
        flex-direction: column;
        align-items: center;
        text-align: center;
    }
    
    .info-item .label {
        font-size: 12px;
        color: #64748b;
        font-weight: 500;
        margin-bottom: 4px;
        text-transform: uppercase;
        letter-spacing: 0.5px;
    }
    
    .info-item .value {
        font-size: 16px;
        font-weight: 600;
        color: #1e293b;
    }
    
    .info-item .value.phonetic {
        font-family: 'Courier New', monospace;
        color: #3b82f6;
        font-size: 14px;
    }
    
    .position-info {
        background: rgba(59, 130, 246, 0.1);
        border-radius: 6px;
        padding: 12px;
        text-align: center;
        border: 1px solid rgba(59, 130, 246, 0.2);
    }
    
    .position-info .label {
        font-size: 12px;
        color: #64748b;
        font-weight: 500;
        margin-right: 8px;
    }
    
    .position-info .value {
        font-family: 'Courier New', monospace;
        font-size: 14px;
        color: #1e293b;
        font-weight: 600;
    }
    
    .stats-section {
        background: rgba(255, 255, 255, 0.9);
        border-radius: 8px;
        padding: 16px;
        border: 1px solid #e2e8f0;
    }
    
    .stats-grid {
        display: grid;
        grid-template-columns: repeat(2, 1fr);
        gap: 12px;
    }
    
    .stat-item {
        display: flex;
        flex-direction: column;
        align-items: center;
        text-align: center;
        padding: 8px;
        background: rgba(248, 250, 252, 0.8);
        border-radius: 6px;
        border: 1px solid #f1f5f9;
    }
    
    .stat-label {
        font-size: 11px;
        color: #64748b;
        font-weight: 500;
        margin-bottom: 4px;
        text-transform: uppercase;
        letter-spacing: 0.5px;
    }
    
    .stat-value {
        font-size: 14px;
        font-weight: 600;
        color: #1e293b;
    }
    
    .stat-value.pos-tag {
        background: linear-gradient(135deg, #fbbf24, #f59e0b);
        color: white;
        padding: 4px 8px;
        border-radius: 4px;
        font-size: 12px;
        font-weight: 600;
    }
    
    .stat-value.collins {
        color: #f59e0b;
        font-size: 16px;
    }
    
    .stat-value.oxford {
        color: #3b82f6;
        font-size: 16px;
    }
    
    .translation-section {
        background: rgba(255, 255, 255, 0.9);
        border-radius: 8px;
        padding: 16px;
        border: 1px solid #e2e8f0;
    }
    
    .section-title {
        font-size: 14px;
        font-weight: 600;
        color: #374151;
        margin-bottom: 12px;
        text-transform: uppercase;
        letter-spacing: 0.5px;
    }
    
    .translation-grid {
        display: grid;
        grid-template-columns: repeat(2, 1fr);
        gap: 8px;
    }
    
    .translation-item {
        display: flex;
        align-items: center;
        padding: 8px 12px;
        background: rgba(248, 250, 252, 0.8);
        border-radius: 6px;
        border: 1px solid #f1f5f9;
    }
    
    .translation-pos {
        font-size: 11px;
        color: #64748b;
        font-weight: 500;
        margin-right: 8px;
        min-width: 40px;
    }
    
    .translation-text {
        font-size: 13px;
        color: #1e293b;
        font-weight: 500;
    }
    
    .definition-section {
        background: rgba(255, 255, 255, 0.9);
        border-radius: 8px;
        padding: 16px;
        border: 1px solid #e2e8f0;
    }
    
    .definition-content {
        font-size: 13px;
        line-height: 1.6;
        color: #374151;
        max-height: 120px;
        overflow-y: auto;
        padding-right: 8px;
    }
    
    .definition-content::-webkit-scrollbar {
        width: 4px;
    }
    
    .definition-content::-webkit-scrollbar-track {
        background: #f1f5f9;
        border-radius: 2px;
    }
    
    .definition-content::-webkit-scrollbar-thumb {
        background: #cbd5e1;
        border-radius: 2px;
    }
    
    .definition-content::-webkit-scrollbar-thumb:hover {
        background: #94a3b8;
    }
    
    /* 关键词时间轴样式 */
    .keyword-timeline-content {
        animation: keywordTimelineFadeIn 0.5s ease-in-out;
    }
    
    @keyframes keywordTimelineFadeIn {
        from {
            opacity: 0;
            transform: translateX(-10px);
        }
        to {
            opacity: 1;
            transform: translateX(0);
        }
    }
    
    .keyword-detail-active {
        animation: keywordDetailPulse 2s infinite;
    }
    
    @keyframes keywordDetailPulse {
        0%, 100% {
            box-shadow: 0 4px 12px rgba(33, 150, 243, 0.2);
        }
        50% {
            box-shadow: 0 6px 16px rgba(33, 150, 243, 0.3);
        }
    }
    
    .badge-warning {
        background-color: #ff9800;
        color: white;
        animation: warningPulse 1.5s infinite;
    }
    
    @keyframes warningPulse {
        0%, 100% {
            transform: scale(1);
            opacity: 1;
        }
        50% {
            transform: scale(1.1);
            opacity: 0.8;
        }
    }
`;
document.head.appendChild(style);

