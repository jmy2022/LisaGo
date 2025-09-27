/**
 * 音频播放器架构 - 重新设计版本
 * 支持跟随功能和声道切换
 */

// 播放器状态管理器
class AudioPlayerState {
    constructor() {
        this.audio = null;
        this.isPlaying = false;
        this.currentTime = 0;
        this.duration = 0;
        this.volume = 1;
        
        // 功能开关
        this.followEnabled = false;
        
        // 当前状态
        this.currentSentence = null;
        this.currentChannel = 0;
        this.followTarget = null;
        
        // 事件监听器
        this.listeners = new Map();
    }
    
    // 状态更新方法
    updateState(newState) {
        Object.assign(this, newState);
        this.notifyListeners('stateChanged', this);
    }
    
    // 事件系统
    addListener(event, callback) {
        if (!this.listeners.has(event)) {
            this.listeners.set(event, []);
        }
        this.listeners.get(event).push(callback);
    }
    
    notifyListeners(event, data) {
        const callbacks = this.listeners.get(event) || [];
        callbacks.forEach(callback => callback(data));
    }
}

// 句子管理器
class SentenceManager {
    constructor(state) {
        this.state = state;
        this.sentences = new Map(); // channel -> sentences[]
        this.currentSentenceIndex = -1;
    }
    
    // 解析JSON数据
    parseTranscriptionData(jsonData) {
        this.sentences.clear();
        
        if (jsonData.recognizedPhrases) {
            jsonData.recognizedPhrases.forEach(phrase => {
                const channel = phrase.channel;
                if (!this.sentences.has(channel)) {
                    this.sentences.set(channel, []);
                }
                
                const sentence = {
                    channel: channel,
                    offset: phrase.offsetInTicks / 10000000, // 转换为秒
                    duration: phrase.durationInTicks / 10000000,
                    endTime: (phrase.offsetInTicks + phrase.durationInTicks) / 10000000,
                    text: phrase.nBest[0].display,
                    words: phrase.nBest[0].displayWords,
                    confidence: phrase.nBest[0].confidence,
                    originalData: phrase // 保留原始数据
                };
                
                this.sentences.get(channel).push(sentence);
            });
        }
        
        console.log('解析转录数据完成:', this.sentences);
    }
    
    // 获取当前时间对应的句子
    getCurrentSentence(time, channel = 0) {
        const channelSentences = this.sentences.get(channel) || [];
        return channelSentences.find(sentence => 
            time >= sentence.offset && time <= sentence.endTime
        );
    }
    
    // 获取所有句子
    getAllSentences(channel = 0) {
        return this.sentences.get(channel) || [];
    }
    
    // 获取句子索引
    getSentenceIndex(sentence, channel = 0) {
        const sentences = this.getAllSentences(channel);
        return sentences.indexOf(sentence);
    }
}



// 跟随滚动管理器
class FollowScrollManager {
    constructor(state, sentenceManager) {
        this.state = state;
        this.sentenceManager = sentenceManager;
        this.lastHighlightedSentence = -1;
    }
    
    // 滚动到句子位置
    scrollToSentence(sentenceIndex, channel = 0) {
        if (!this.state.followEnabled) {
            console.log('跟随功能未启用');
            return;
        }
        
        const sentences = this.sentenceManager.getAllSentences(channel);
        if (sentenceIndex < 0 || sentenceIndex >= sentences.length) {
            console.error('句子索引超出范围:', sentenceIndex);
            return;
        }
        
        const targetBlock = document.querySelector(`[data-sentence-index="${sentenceIndex}"][data-channel="${channel}"]`);
        if (!targetBlock) {
            console.warn('未找到目标句子块:', sentenceIndex, channel);
            return;
        }
        
        const container = document.querySelector('.container');
        if (!container) {
            console.warn('未找到容器元素');
            return;
        }
        
        // 计算滚动位置
        const containerRect = container.getBoundingClientRect();
        const blockRect = targetBlock.getBoundingClientRect();
        const targetScrollTop = container.scrollTop + blockRect.top - containerRect.top - (containerRect.height * 0.3);
        
        // 平滑滚动
        container.scrollTo({
            top: targetScrollTop,
            behavior: 'smooth'
        });
        
        console.log(`滚动到句子 ${sentenceIndex}，目标位置: ${targetScrollTop}`);
    }
    
    // 处理句子高亮和跟随
    handleSentenceHighlight(currentTime, channel = 0) {
        const sentence = this.sentenceManager.getCurrentSentence(currentTime, channel);
        const sentenceIndex = sentence ? this.sentenceManager.getSentenceIndex(sentence, channel) : -1;
        
        // 更新高亮
        this.updateSentenceHighlight(sentenceIndex);
        
        // 处理跟随
        if (this.state.followEnabled && sentenceIndex !== this.lastHighlightedSentence && sentenceIndex !== -1) {
            this.lastHighlightedSentence = sentenceIndex;
            this.scrollToSentence(sentenceIndex, channel);
        }
    }
    
    // 更新句子高亮
    updateSentenceHighlight(sentenceIndex) {
        const sentenceBlocks = document.querySelectorAll('.sentence-block');
        sentenceBlocks.forEach((block, index) => {
            if (index === sentenceIndex) {
                block.style.borderColor = '#3b82f6';
                block.style.backgroundColor = '#f0f9ff';
                block.style.boxShadow = '0 0 0 2px rgba(59, 130, 246, 0.2)';
            } else {
                block.style.borderColor = '#e5e7eb';
                block.style.backgroundColor = 'transparent';
                block.style.boxShadow = 'none';
            }
        });
    }
}

// 声道管理器
class ChannelManager {
    constructor(state, sentenceManager) {
        this.state = state;
        this.sentenceManager = sentenceManager;
        this.currentChannel = 0;
        this.channels = [];
    }
    
    // 初始化声道
    initChannels(jsonData) {
        if (jsonData.recognizedPhrases) {
            this.channels = [...new Set(jsonData.recognizedPhrases.map(phrase => phrase.channel))];
        }
        this.currentChannel = this.channels[0] || 0;
        this.state.currentChannel = this.currentChannel;
    }
    
    // 切换声道
    switchChannel(channel) {
        if (!this.channels.includes(channel)) {
            console.error('声道不存在:', channel);
            return;
        }
        
        this.currentChannel = channel;
        this.state.currentChannel = channel;
        
        // 隐藏所有声道内容
        document.querySelectorAll('.channel-content').forEach(content => {
            content.style.display = 'none';
        });
        
        // 显示选中声道
        const selectedContent = document.getElementById(`channel-${channel}`);
        if (selectedContent) {
            selectedContent.style.display = 'block';
        }
        
        // 更新tab状态
        this.updateTabState(channel);
        
        console.log(`切换到声道 ${channel}`);
    }
    
    // 更新tab状态
    updateTabState(activeChannel) {
        document.querySelectorAll('.tab-button').forEach(button => {
            button.classList.remove('border-blue-500', 'text-blue-600');
            button.classList.add('border-transparent', 'text-gray-500');
        });
        
        const activeButton = document.querySelector(`[data-channel="${activeChannel}"]`);
        if (activeButton) {
            activeButton.classList.remove('border-transparent', 'text-gray-500');
            activeButton.classList.add('border-blue-500', 'text-blue-600');
        }
    }
}

// 主播放器类
class AudioPlayer {
    constructor(audioUrl) {
        this.state = new AudioPlayerState();
        this.sentenceManager = new SentenceManager(this.state);
        this.followManager = new FollowScrollManager(this.state, this.sentenceManager);
        this.channelManager = new ChannelManager(this.state, this.sentenceManager);
        
        this.initAudio(audioUrl);
        this.bindEvents();
        this.setupEventListeners();
    }
    
    // 初始化音频
    initAudio(audioUrl) {
        this.state.audio = new Audio(audioUrl);
        
        // 音频事件监听
        this.state.audio.addEventListener('loadedmetadata', () => {
            this.state.duration = this.state.audio.duration;
            this.state.notifyListeners('durationLoaded', this.state.duration);
        });
        
        this.state.audio.addEventListener('timeupdate', () => {
            this.state.currentTime = this.state.audio.currentTime;
            this.state.notifyListeners('timeUpdate', this.state.currentTime);
            
            // 处理句子高亮和跟随
            this.followManager.handleSentenceHighlight(this.state.currentTime, this.state.currentChannel);
        });
        
        this.state.audio.addEventListener('ended', () => {
            this.handleAudioEnded();
        });
    }
    
    // 绑定UI事件
    bindEvents() {
        // 播放/暂停
        const playPauseBtn = document.getElementById('playPauseBtn');
        if (playPauseBtn) {
            playPauseBtn.addEventListener('click', () => this.togglePlayPause());
        }
        
        // 跟随功能
        const followBtn = document.getElementById('followBtn');
        if (followBtn) {
            followBtn.addEventListener('click', () => this.toggleFollow());
        }
        
        // 进度条
        const progressBar = document.getElementById('progressBar');
        if (progressBar) {
            progressBar.addEventListener('input', (e) => {
                const time = (e.target.value / 100) * this.state.duration;
                this.seekTo(time);
            });
        }
        
        // 音量控制
        const volumeSlider = document.getElementById('volumeSlider');
        if (volumeSlider) {
            volumeSlider.addEventListener('input', (e) => {
                const volume = e.target.value / 100;
                this.state.audio.volume = volume;
                this.state.volume = volume;
            });
        }
    }
    
    // 设置事件监听器
    setupEventListeners() {
        // 播放状态变化
        this.state.addListener('playStateChanged', (isPlaying) => {
            const playIcon = document.getElementById('playIcon');
            if (playIcon) {
                playIcon.className = isPlaying ? 'fas fa-pause' : 'fas fa-play';
            }
        });
        
        // 跟随状态变化
        this.state.addListener('followStateChanged', (enabled) => {
            const followIcon = document.getElementById('followIcon');
            if (followIcon) {
                followIcon.className = enabled ? 'fas fa-crosshairs text-green-600' : 'fas fa-crosshairs';
            }
        });
        
        // 时间更新
        this.state.addListener('timeUpdate', (currentTime) => {
            const currentTimeSpan = document.getElementById('currentTime');
            const progressBar = document.getElementById('progressBar');
            
            if (currentTimeSpan) {
                currentTimeSpan.textContent = this.formatTime(currentTime);
            }
            
            if (progressBar && this.state.duration > 0) {
                const progress = (currentTime / this.state.duration) * 100;
                progressBar.value = progress;
            }
        });
        
        // 时长加载
        this.state.addListener('durationLoaded', (duration) => {
            const durationSpan = document.getElementById('duration');
            if (durationSpan) {
                durationSpan.textContent = this.formatTime(duration);
            }
        });
    }
    
    // 播放/暂停切换
    togglePlayPause() {
        if (this.state.isPlaying) {
            this.state.audio.pause();
            this.state.isPlaying = false;
        } else {
            this.state.audio.play();
            this.state.isPlaying = true;
        }
        this.state.notifyListeners('playStateChanged', this.state.isPlaying);
    }
    
    // 跟随功能切换
    toggleFollow() {
        this.state.followEnabled = !this.state.followEnabled;
        this.state.notifyListeners('followStateChanged', this.state.followEnabled);
        
        console.log('跟随功能状态:', this.state.followEnabled);
    }
    
    // 跳转到指定时间
    seekTo(time) {
        this.state.audio.currentTime = time;
    }
    
    // 跳转到句子
    seekToSentence(sentenceIndex, channel = 0) {
        const sentences = this.sentenceManager.getAllSentences(channel);
        if (sentenceIndex >= 0 && sentenceIndex < sentences.length) {
            const sentence = sentences[sentenceIndex];
            this.seekTo(sentence.offset);
            
            console.log(`跳转到句子 ${sentenceIndex}:`, sentence);
        } else {
            console.error('句子索引超出范围:', sentenceIndex);
        }
    }
    
    // 处理音频结束
    handleAudioEnded() {
        this.state.isPlaying = false;
        this.state.notifyListeners('playStateChanged', false);
    }
    
    // 加载转录数据
    loadTranscriptionData(jsonData) {
        this.sentenceManager.parseTranscriptionData(jsonData);
        this.channelManager.initChannels(jsonData);
    }
    
    // 切换声道
    switchChannel(channel) {
        this.channelManager.switchChannel(channel);
    }
    
    // 格式化时间
    formatTime(seconds) {
        const mins = Math.floor(seconds / 60);
        const secs = Math.floor(seconds % 60);
        return `${mins}:${secs.toString().padStart(2, '0')}`;
    }
    
    // 调试方法
    debug() {
        console.log('=== 播放器调试信息 ===');
        console.log('状态:', {
            isPlaying: this.state.isPlaying,
            followEnabled: this.state.followEnabled,
            currentTime: this.state.currentTime,
            duration: this.state.duration,
            currentChannel: this.state.currentChannel
        });
        console.log('声道:', this.channelManager.channels);
        console.log('句子数量:', this.sentenceManager.getAllSentences(this.state.currentChannel).length);
        console.log('======================');
    }
}

// 全局函数
window.createAudioPlayer = function(audioUrl) {
    return new AudioPlayer(audioUrl);
};

window.seekToSentence = function(index, channel) {
    if (window.player) {
        window.player.seekToSentence(index, channel);
    }
};

window.toggleLoop = function() {
    if (window.player) {
        window.player.toggleLoop();
    }
};

window.toggleFollow = function() {
    if (window.player) {
        window.player.toggleFollow();
    }
};

window.debugPlayer = function() {
    if (window.player) {
        window.player.debug();
    }
}; 