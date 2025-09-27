// 音频标签页专用JavaScript模块
class AudioTabPlayer {
    constructor(config) {
        this.config = config;
        this.sentenceOffset = config.sentenceOffset;
        this.startTime = config.startTime;
        this.sentenceDuration = config.sentenceDuration;
        
        // 音频播放器状态
        this.audio = null;
        this.isPlaying = false;
        this.isLooping = false;
        
        this.init();
    }
    
    init() {
        console.log('初始化音频标签页播放器');
        this.initAudioPlayer();
        this.setupAudioControls();
        this.setupAudioEvents();
        this.setupKeyboardShortcuts();
    }
    
    // 音频播放器初始化
    initAudioPlayer() {
        const audioUrl = `/audio/sentence/${this.config.sentenceId}`;
        this.audio = new Audio(audioUrl);
        console.log('音频播放器初始化完成，URL:', audioUrl);
    }
    
    setupAudioControls() {
        const playPauseBtn = document.getElementById('playPauseBtn');
        const progressBar = document.getElementById('progressBar');
        const loopBtn = document.getElementById('loopBtn');
        const volumeBtn = document.getElementById('volumeBtn');
        const volumeSlider = document.getElementById('volumeSlider');
        
        // 播放/暂停按钮
        if (playPauseBtn) {
            playPauseBtn.addEventListener('click', () => this.toggleAudioPlayback());
        }
        
        // 循环播放按钮
        if (loopBtn) {
            loopBtn.addEventListener('click', () => this.toggleAudioLoop());
        }
        
        // 进度条控制
        if (progressBar) {
            progressBar.addEventListener('input', (e) => {
                const seekTime = (e.target.value / 100) * this.audio.duration;
                this.audio.currentTime = seekTime;
            });
        }
        
        // 音量控制
        if (volumeSlider) {
            volumeSlider.addEventListener('input', (e) => {
                const volume = e.target.value / 100;
                this.audio.volume = volume;
                this.updateVolumeIcon(volume);
            });
        }
        
        if (volumeBtn) {
            volumeBtn.addEventListener('click', () => this.toggleMute());
        }
    }
    
    setupAudioEvents() {
        this.audio.addEventListener('loadedmetadata', () => {
            const durationSpan = document.getElementById('duration');
            if (durationSpan) {
                durationSpan.textContent = this.formatTime(this.audio.duration);
            }
        });
        
        this.audio.addEventListener('timeupdate', () => {
            this.updateAudioProgress();
            this.highlightCurrentWord(this.audio.currentTime * 1000);
        });
        
        this.audio.addEventListener('ended', () => {
            this.handleAudioEnded();
        });
    }
    
    setupKeyboardShortcuts() {
        document.addEventListener('keydown', (e) => {
            if (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA') {
                return;
            }
            
            switch(e.code) {
                case 'Space':
                    e.preventDefault();
                    this.toggleAudioPlayback();
                    break;
            }
        });
    }
    
    toggleAudioPlayback() {
        if (this.isPlaying) {
            this.audio.pause();
            this.updatePlayIcon('play');
            this.isPlaying = false;
        } else {
            this.audio.currentTime = 0;
            this.audio.play().then(() => {
                this.updatePlayIcon('pause');
                this.isPlaying = true;
                this.clearWordHighlights();
            }).catch(error => {
                console.error('音频播放失败:', error);
                this.showToast('音频播放失败: ' + error.message, 'error');
            });
        }
    }
    
    toggleAudioLoop() {
        this.isLooping = !this.isLooping;
        const loopBtn = document.getElementById('loopBtn');
        const loopIcon = document.getElementById('loopIcon');
        
        if (this.isLooping) {
            loopIcon.className = 'fas fa-redo text-blue-500';
            loopBtn.classList.add('btn-primary');
            loopBtn.classList.remove('btn-ghost');
            this.showToast('循环播放已开启', 'success');
        } else {
            loopIcon.className = 'fas fa-redo';
            loopBtn.classList.remove('btn-primary');
            loopBtn.classList.add('btn-ghost');
            this.showToast('循环播放已关闭', 'info');
        }
    }
    
    updateAudioProgress() {
        const progress = (this.audio.currentTime / this.audio.duration) * 100;
        const progressBar = document.getElementById('progressBar');
        const currentTimeSpan = document.getElementById('currentTime');
        
        if (progressBar) {
            progressBar.value = progress;
        }
        if (currentTimeSpan) {
            currentTimeSpan.textContent = this.formatTime(this.audio.currentTime);
        }
    }
    
    handleAudioEnded() {
        this.updatePlayIcon('play');
        this.isPlaying = false;
        
        if (this.isLooping) {
            this.audio.currentTime = 0;
            this.audio.play().then(() => {
                this.updatePlayIcon('pause');
                this.isPlaying = true;
            }).catch(error => {
                console.error('循环播放失败:', error);
            });
        }
    }
    
    // 单词高亮功能
    highlightCurrentWord(currentTime) {
        const wordItems = document.querySelectorAll('.word-item');
        
        wordItems.forEach((wordItem, index) => {
            const wordOffset = parseInt(wordItem.dataset.offset);
            const wordDuration = parseInt(wordItem.dataset.duration);
            const wordEndTime = wordOffset + wordDuration;
            
            // 调整单词时间范围，抵消句子的偏移量
            const adjustedWordOffset = wordOffset - this.sentenceOffset;
            const adjustedWordEndTime = wordEndTime - this.sentenceOffset;
            
            // 清除之前的高亮
            wordItem.classList.remove('bg-red-500', 'text-white', 'font-bold', 'underline', 'text-red-600', 'font-semibold', 'px-1', 'py-0.5', 'rounded');
            
            // 检查当前时间是否在调整后的单词时间范围内
            if (currentTime >= adjustedWordOffset && currentTime <= adjustedWordEndTime) {
                wordItem.classList.add('bg-red-500', 'text-white', 'font-bold', 'underline', 'px-1', 'py-0.5', 'rounded');
            }
        });
    }
    
    clearWordHighlights() {
        const wordItems = document.querySelectorAll('.word-item');
        wordItems.forEach(wordItem => {
            wordItem.classList.remove('bg-red-500', 'text-white', 'font-bold', 'underline', 'text-red-600', 'font-semibold', 'px-1', 'py-0.5', 'rounded');
        });
    }
    
    // 工具函数
    updatePlayIcon(state) {
        const playIcon = document.getElementById('playIcon');
        if (playIcon) {
            playIcon.className = state === 'play' ? 'fas fa-play' : 'fas fa-pause';
        }
    }
    
    updateVolumeIcon(volume) {
        const volumeBtn = document.getElementById('volumeBtn');
        if (volumeBtn) {
            const volumeIcon = volumeBtn.querySelector('i');
            if (volume === 0) {
                volumeIcon.className = 'fas fa-volume-mute';
            } else if (volume < 0.5) {
                volumeIcon.className = 'fas fa-volume-down';
            } else {
                volumeIcon.className = 'fas fa-volume-up';
            }
        }
    }
    
    toggleMute() {
        const volumeBtn = document.getElementById('volumeBtn');
        const volumeSlider = document.getElementById('volumeSlider');
        
        if (this.audio.volume > 0) {
            this.audio.volume = 0;
            volumeSlider.value = 0;
            volumeBtn.querySelector('i').className = 'fas fa-volume-mute';
        } else {
            this.audio.volume = 1;
            volumeSlider.value = 100;
            volumeBtn.querySelector('i').className = 'fas fa-volume-up';
        }
    }
    
    formatTime(seconds) {
        if (isNaN(seconds)) return '0:00';
        const mins = Math.floor(seconds / 60);
        const secs = Math.floor(seconds % 60);
        return `${mins}:${secs.toString().padStart(2, '0')}`;
    }
    
    showToast(message, type = 'info') {
        console.log(`${type.toUpperCase()}: ${message}`);
    }
    

}

// 页面加载完成后初始化音频标签页
document.addEventListener('DOMContentLoaded', function() {
    if (window.sentenceConfig && window.sentenceConfig.activeTab === 'audio') {
        window.audioPlayer = new AudioTabPlayer(window.sentenceConfig);
    }
});
