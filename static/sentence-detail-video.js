// 视频标签页专用JavaScript模块
class VideoTabPlayer {
    constructor(config) {
        this.config = config;
        this.sentenceOffset = config.sentenceOffset;
        this.startTime = config.startTime;
        this.endTime = config.endTime;
        this.sentenceDuration = config.sentenceDuration;
        
        // 视频播放器状态
        this.videoPlayer = null;
        this.isVideoPlaying = false;
        this.isVideoLooping = false;
        this.videoPlayIcon = null;
        
        this.init();
    }
    
    init() {
        console.log('初始化视频标签页播放器');
        this.initVideoPlayer();
        this.setupVideoControls();
        this.setupVideoEvents();
        this.setupVideoUI();
        this.setupKeyboardShortcuts();
    }
    
    // 视频播放器初始化
    initVideoPlayer() {
        this.videoPlayer = document.getElementById('sentenceVideo');
        if (!this.videoPlayer) {
            console.warn('视频播放器元素未找到');
            return;
        }
        console.log('视频播放器初始化完成');
    }
    
    setupVideoControls() {
        const playSentenceBtn = document.getElementById('playSentenceBtn');
        this.videoPlayIcon = document.getElementById('videoPlayIcon');
        const videoLoopBtn = document.getElementById('videoLoopBtn');
        const videoProgressBar = document.getElementById('videoProgressBar');
        const videoDuration = document.getElementById('videoDuration');
        const volumeBtn = document.getElementById('videoVolumeBtn');
        const volumeSlider = document.getElementById('videoVolumeSlider');
        
        // 设置持续时间显示
        if (videoDuration) {
            videoDuration.textContent = this.formatTime(this.sentenceDuration);
        }
        
        // 播放/暂停按钮
        if (playSentenceBtn) {
            playSentenceBtn.addEventListener('click', () => this.toggleVideoPlayback());
        }
        
        // 循环播放按钮
        if (videoLoopBtn) {
            videoLoopBtn.addEventListener('click', () => this.toggleVideoLoop());
        }
        
        // 进度条控制
        if (videoProgressBar) {
            videoProgressBar.addEventListener('input', (e) => {
                const progress = e.target.value / 100;
                const newTime = this.startTime + (progress * this.sentenceDuration);
                const clampedTime = Math.max(this.startTime, Math.min(this.endTime, newTime));
                this.videoPlayer.currentTime = clampedTime;
            });
        }
        
        // 音量控制
        if (volumeSlider) {
            volumeSlider.addEventListener('input', (e) => {
                const volume = e.target.value / 100;
                this.videoPlayer.volume = volume;
            });
        }
    }
    
    setupVideoEvents() {
        this.videoPlayer.addEventListener('timeupdate', () => {
            this.updateVideoProgress();
            
            const relativeTime = (this.videoPlayer.currentTime - this.startTime) * 1000;
            if (relativeTime >= 0) {
                this.highlightCurrentWord(relativeTime);
            }
            
            // 检查是否超出句子时间范围
            if (this.videoPlayer.currentTime >= this.endTime) {
                this.handleVideoEnded();
            }
        });
    }
    
    setupVideoUI() {
        // 设置视频尺寸控制按钮
        const smallBtn = document.querySelector('button[onclick*="changeVideoSize(\'small\')"]');
        const fullBtn = document.querySelector('button[onclick*="changeVideoSize(\'full\')"]');
        const fullscreenBtn = document.querySelector('button[onclick*="toggleFullscreen()"]');
        
        if (smallBtn) {
            smallBtn.addEventListener('click', () => this.changeVideoSize('small'));
        }
        if (fullBtn) {
            fullBtn.addEventListener('click', () => this.changeVideoSize('full'));
        }
        if (fullscreenBtn) {
            fullscreenBtn.addEventListener('click', () => this.toggleFullscreen());
        }
    }
    
    setupKeyboardShortcuts() {
        document.addEventListener('keydown', (e) => {
            if (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA') {
                return;
            }
            
            switch(e.code) {
                case 'Space':
                    e.preventDefault();
                    this.toggleVideoPlayback();
                    break;
                case 'KeyF':
                    e.preventDefault();
                    this.toggleFullscreen();
                    break;
            }
        });
    }
    
    toggleVideoPlayback() {
        if (this.isVideoPlaying) {
            this.videoPlayer.pause();
            this.updateVideoPlayIcon('play');
            this.isVideoPlaying = false;
        } else {
            this.playSentenceVideo();
        }
    }
    
    playSentenceVideo() {
        if (this.videoPlayer.currentTime < this.startTime || this.videoPlayer.currentTime >= this.endTime) {
            this.videoPlayer.currentTime = this.startTime;
        }
        
        this.videoPlayer.play().then(() => {
            this.updateVideoPlayIcon('pause');
            this.isVideoPlaying = true;
            this.clearWordHighlights();
            
            // 设置定时器，在句子结束时停止
            setTimeout(() => {
                if (this.isVideoPlaying) {
                    this.handleVideoEnded();
                }
            }, this.sentenceDuration * 1000);
        }).catch(error => {
            console.error('视频播放失败:', error);
            this.showToast('视频播放失败: ' + error.message, 'error');
        });
    }
    
    toggleVideoLoop() {
        this.isVideoLooping = !this.isVideoLooping;
        const videoLoopBtn = document.getElementById('videoLoopBtn');
        const videoLoopIcon = document.getElementById('videoLoopIcon');
        
        if (this.isVideoLooping) {
            videoLoopIcon.className = 'fas fa-redo text-blue-500';
            videoLoopBtn.classList.add('btn-primary');
            videoLoopBtn.classList.remove('btn-ghost');
            this.showToast('视频循环播放已开启', 'success');
        } else {
            videoLoopIcon.className = 'fas fa-redo';
            videoLoopBtn.classList.remove('btn-primary');
            videoLoopBtn.classList.add('btn-ghost');
            this.showToast('视频循环播放已关闭', 'info');
        }
    }
    
    updateVideoProgress() {
        const currentTime = this.videoPlayer.currentTime;
        const relativeTime = currentTime - this.startTime;
        
        const videoCurrentTime = document.getElementById('videoCurrentTime');
        const videoProgressBar = document.getElementById('videoProgressBar');
        
        if (videoCurrentTime) {
            videoCurrentTime.textContent = this.formatTime(Math.max(0, relativeTime));
        }
        
        if (videoProgressBar && this.sentenceDuration > 0) {
            const progress = Math.min(100, Math.max(0, (relativeTime / this.sentenceDuration) * 100));
            videoProgressBar.value = progress;
        }
    }
    
    handleVideoEnded() {
        this.videoPlayer.pause();
        this.videoPlayer.currentTime = this.startTime;
        this.updateVideoPlayIcon('play');
        this.isVideoPlaying = false;
        
        if (this.isVideoLooping) {
            setTimeout(() => {
                this.videoPlayer.currentTime = this.startTime;
                this.playSentenceVideo();
            }, 500);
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
    updateVideoPlayIcon(state) {
        if (this.videoPlayIcon) {
            this.videoPlayIcon.className = state === 'play' ? 'fas fa-play' : 'fas fa-pause';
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
    

    
    // 视频控制功能
    changeVideoSize(size) {
        const videoWrapper = document.getElementById('videoWrapper');
        const buttons = document.querySelectorAll('.video-container button');
        
        buttons.forEach(btn => {
            btn.classList.remove('btn-primary');
            btn.classList.add('btn-outline');
        });
        
        switch(size) {
            case 'small':
                videoWrapper.className = 'max-w-md w-full';
                buttons[0].classList.remove('btn-outline');
                buttons[0].classList.add('btn-primary');
                break;
            case 'full':
                videoWrapper.className = 'w-full';
                buttons[1].classList.remove('btn-outline');
                buttons[1].classList.add('btn-primary');
                break;
        }
    }
    
    toggleFullscreen() {
        const video = document.getElementById('sentenceVideo');
        const fullscreenBtn = document.querySelector('.video-container button:last-child');
        
        if (!document.fullscreenElement) {
            if (video.requestFullscreen) {
                video.requestFullscreen();
            } else if (video.webkitRequestFullscreen) {
                video.webkitRequestFullscreen();
            } else if (video.msRequestFullscreen) {
                video.msRequestFullscreen();
            }
            fullscreenBtn.textContent = '退出全屏';
            fullscreenBtn.classList.remove('btn-outline');
            fullscreenBtn.classList.add('btn-primary');
        } else {
            if (document.exitFullscreen) {
                document.exitFullscreen();
            } else if (document.webkitExitFullscreen) {
                document.webkitExitFullscreen();
            } else if (document.msExitFullscreen) {
                document.msExitFullscreen();
            }
            fullscreenBtn.textContent = '全屏';
            fullscreenBtn.classList.remove('btn-primary');
            fullscreenBtn.classList.add('btn-outline');
        }
    }
}

// 页面加载完成后初始化视频标签页
document.addEventListener('DOMContentLoaded', function() {
    if (window.sentenceConfig && window.sentenceConfig.activeTab === 'video') {
        window.videoPlayer = new VideoTabPlayer(window.sentenceConfig);
    }
    
    // 监听全屏状态变化
    document.addEventListener('fullscreenchange', function() {
        const fullscreenBtn = document.querySelector('.video-container button:last-child');
        if (!document.fullscreenElement && fullscreenBtn) {
            fullscreenBtn.textContent = '全屏';
            fullscreenBtn.classList.remove('btn-primary');
            fullscreenBtn.classList.add('btn-outline');
        }
    });
});
