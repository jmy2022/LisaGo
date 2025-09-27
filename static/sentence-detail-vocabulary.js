// 词汇标签页专用JavaScript模块
class VocabularyTabPlayer {
    constructor(config) {
        this.config = config;
        
        // 词汇功能状态
        this.currentWordIndex = 0;
        this.wordCards = [];
        
        this.init();
    }
    
    init() {
        console.log('初始化词汇标签页播放器');
        this.initVocabularyData();
        this.setupVocabularyUI();
        this.setupVocabularyControls();
        this.setupKeyboardShortcuts();
    }
    
    // 词汇数据初始化
    initVocabularyData() {
        this.wordCards = document.querySelectorAll('.word-card');
        console.log(`找到 ${this.wordCards.length} 个词汇卡片`);
        
        if (this.wordCards.length > 0) {
            this.wordCards[0].classList.add('ring-2', 'ring-blue-500');
            this.currentWordIndex = 0;
        }
    }
    
    setupVocabularyUI() {
        // 为每个词汇卡片添加点击事件
        this.wordCards.forEach((card, index) => {
            card.addEventListener('click', () => {
                this.selectWordCard(index);
            });
        });
    }
    
    setupVocabularyControls() {
        // 设置词汇导航按钮
        const prevBtn = document.querySelector('button[onclick*="playPreviousWord"]');
        const nextBtn = document.querySelector('button[onclick*="playNextWord"]');
        const addBtn = document.querySelector('button[onclick*="addCurrentWordToVocabulary"]');
        
        if (prevBtn) {
            prevBtn.addEventListener('click', () => this.playPreviousWord());
        }
        if (nextBtn) {
            nextBtn.addEventListener('click', () => this.playNextWord());
        }
        if (addBtn) {
            addBtn.addEventListener('click', () => this.addCurrentWordToVocabulary());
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
                    this.playCurrentWord();
                    break;
                case 'KeyW':
                    e.preventDefault();
                    this.playNextWord();
                    break;
                case 'KeyS':
                    e.preventDefault();
                    this.playPreviousWord();
                    break;
                case 'KeyA':
                    e.preventDefault();
                    this.addCurrentWordToVocabulary();
                    break;
            }
        });
    }
    
    selectWordCard(index) {
        this.currentWordIndex = index;
        this.highlightCurrentWordCard();
    }
    
    playNextWord() {
        if (this.wordCards.length === 0) return;
        
        this.currentWordIndex = (this.currentWordIndex + 1) % this.wordCards.length;
        this.highlightCurrentWordCard();
        this.playCurrentWord();
    }
    
    playPreviousWord() {
        if (this.wordCards.length === 0) return;
        
        this.currentWordIndex = (this.currentWordIndex - 1 + this.wordCards.length) % this.wordCards.length;
        this.highlightCurrentWordCard();
        this.playCurrentWord();
    }
    

    
    highlightCurrentWordCard() {
        this.wordCards.forEach(card => card.classList.remove('ring-2', 'ring-blue-500'));
        this.wordCards[this.currentWordIndex].classList.add('ring-2', 'ring-blue-500');
    }
    
    playCurrentWord() {
        const currentCard = this.wordCards[this.currentWordIndex];
        const playBtn = currentCard.querySelector('button[onclick*="playWordAudio"]');
        
        if (playBtn) {
            playBtn.click();
        }
    }
    
    showToast(message, type = 'info') {
        console.log(`${type.toUpperCase()}: ${message}`);
    }
    

}

// 全局函数，供HTML调用
window.playWordAudio = function(wordId) {
    console.log(`播放词汇音频: 词汇ID=${wordId}`);
    
    // 使用新的词汇音频接口
    const wordAudioUrl = `/audio/word/${wordId}`;
    
    const wordAudio = new Audio(wordAudioUrl);
    wordAudio.play().then(() => {
        console.log('词汇音频开始播放');
    }).catch(error => {
        console.error('词汇音频播放失败:', error);
    });
};


function toggleKeyword(wordId, isKeyword) {
    // 发送 AJAX 请求更新关键词状态 /sentence/keyword/:wordI
    fetch('/admin/sentence/keyword/' + wordId, {
        method: 'PUT',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({
            keyword: isKeyword
        })
    })
        .then(response => {
            if (!response.ok) {
                throw new Error('网络响应错误');
            }
            return response.json();
        })
        .then(data => {
            if (data.success) {
                // 更新成功，可以添加一些视觉反馈
                console.log('关键词状态更新成功');

                // 更新页面上的星星显示
                const button = document.querySelector(`button[onclick*="${wordId}"]`);
                if (button) {
                    const icon = button.querySelector('i');
                    if (icon) {
                        if (isKeyword) {
                            icon.className = 'fas fa-star text-yellow-600';
                            button.title = '取消关键词标记';
                            button.onclick = () => toggleKeyword(wordId, false);
                        } else {
                            icon.className = 'far fa-star text-gray-400';
                            button.title = '标记为关键词';
                            button.onclick = () => toggleKeyword(wordId, true);
                        }
                    }
                }

                // 更新隐藏的checkbox状态
                const checkbox = document.querySelector(`input[data-word-id="${wordId}"]`);
                if (checkbox) {
                    checkbox.checked = isKeyword;
                }

                // 可选：显示成功提示
                const toast = document.createElement('div');
                toast.className = 'fixed top-4 right-4 bg-green-500 text-white px-4 py-2 rounded-lg shadow-lg z-50';
                toast.textContent = isKeyword ? '已标记为关键词' : '已取消关键词标记';
                document.body.appendChild(toast);

                // 3秒后自动移除提示
                setTimeout(() => {
                    document.body.removeChild(toast);
                }, 3000);
            }
        })
        .catch(error => {
            console.error('更新关键词状态失败:', error);

            // 显示错误提示
            const toast = document.createElement('div');
            toast.className = 'fixed top-4 right-4 bg-red-500 text-white px-4 py-2 rounded-lg shadow-lg z-50';
            toast.textContent = '更新失败，请重试';
            document.body.appendChild(toast);

            // 3秒后自动移除提示
            setTimeout(() => {
                document.body.removeChild(toast);
            }, 3000);

            // 恢复原来的状态
            const checkbox = document.querySelector(`input[data-word-id="${wordId}"]`);
            if (checkbox) {
                checkbox.checked = !isKeyword;
            }
        });
}

// 页面加载完成后初始化词汇标签页
document.addEventListener('DOMContentLoaded', function() {
    if (window.sentenceConfig && window.sentenceConfig.activeTab === 'vocabulary') {
        window.vocabularyPlayer = new VocabularyTabPlayer(window.sentenceConfig);
    }
});
