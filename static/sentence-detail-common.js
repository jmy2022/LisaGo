// 句子详情页公共JavaScript模块
// 这个文件包含所有分页通用的功能，不依赖于特定的tab

// 全局配置
window.sentenceDetailConfig = {
    // 全局状态
    isInitialized: false,
    
    // 初始化公共功能
    init() {
        if (this.isInitialized) {
            console.log('公共功能已经初始化过了');
            return;
        }
        
        console.log('初始化句子详情页公共功能');
        this.setupGlobalKeyboardShortcuts();
        this.setupGlobalNavigation();
        this.isInitialized = true;
    },
    
    // 设置全局键盘快捷键
    setupGlobalKeyboardShortcuts() {
        document.addEventListener('keydown', (e) => {
            // 如果焦点在输入框或文本区域，不处理快捷键
            if (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA') {
                return;
            }
            
            // 如果按住了Ctrl、Alt、Shift等修饰键，不处理
            if (e.ctrlKey || e.altKey || e.metaKey) {
                return;
            }
            
            switch(e.code) {
                case 'ArrowLeft':
                    e.preventDefault();
                    this.navigateToPreviousSentence();
                    break;
                case 'ArrowRight':
                    e.preventDefault();
                    this.navigateToNextSentence();
                    break;
            }
        });
        
        console.log('全局键盘快捷键已设置');
    },
    
    // 设置全局导航
    setupGlobalNavigation() {
        // 为导航按钮添加点击事件（使用兼容性更好的方法）
        const allLinks = document.querySelectorAll('a[href*="/admin/sentence/"]');
        
        allLinks.forEach(link => {
            const leftIcon = link.querySelector('i.fa-chevron-left');
            const rightIcon = link.querySelector('i.fa-chevron-right');
            
            if (leftIcon) {
                link.addEventListener('click', (e) => {
                    console.log('点击上一句按钮');
                });
            }
            
            if (rightIcon) {
                link.addEventListener('click', (e) => {
                    console.log('点击下一句按钮');
                });
            }
        });
    },
    
    // 导航到上一句
    navigateToPreviousSentence() {
        console.log('尝试导航到上一句');
        const allLinks = document.querySelectorAll('a[href*="/admin/sentence/"]');
        for (const link of allLinks) {
            const icon = link.querySelector('i.fa-chevron-left');
            if (icon) {
                console.log('找到上一句链接:', link.href);
                window.location.href = link.href;
                return;
            }
        }
        console.log('没有找到上一句链接');
    },
    
    // 导航到下一句
    navigateToNextSentence() {
        console.log('尝试导航到下一句');
        const allLinks = document.querySelectorAll('a[href*="/admin/sentence/"]');
        for (const link of allLinks) {
            const icon = link.querySelector('i.fa-chevron-right');
            if (icon) {
                console.log('找到下一句链接:', link.href);
                window.location.href = link.href;
                return;
            }
        }
        console.log('没有找到下一句链接');
    },
    
    // 工具函数：格式化时间
    formatTime(seconds) {
        if (isNaN(seconds)) return '0:00';
        const mins = Math.floor(seconds / 60);
        const secs = Math.floor(seconds % 60);
        return `${mins}:${secs.toString().padStart(2, '0')}`;
    },
    
    // 工具函数：显示消息
    showToast(message, type = 'info') {
        console.log(`${type.toUpperCase()}: ${message}`);
        // 这里可以添加更美观的toast显示
    },
    
    // 工具函数：检查元素是否存在
    elementExists(selector) {
        return document.querySelector(selector) !== null;
    },
    
    // 工具函数：安全地获取元素
    getElement(selector) {
        return document.querySelector(selector);
    },
    
    // 工具函数：安全地获取多个元素
    getElements(selector) {
        return document.querySelectorAll(selector);
    }
};

// 全局导航函数（为了兼容性，保持原有的函数名）
function navigateToPreviousSentence() {
    window.sentenceDetailConfig.navigateToPreviousSentence();
}

function navigateToNextSentence() {
    window.sentenceDetailConfig.navigateToNextSentence();
}

// 页面加载完成后初始化公共功能
document.addEventListener('DOMContentLoaded', function() {
    console.log('页面加载完成，初始化公共功能');
    window.sentenceDetailConfig.init();
});

// 导出到全局作用域，供其他模块使用
window.navigateToPreviousSentence = navigateToPreviousSentence;
window.navigateToNextSentence = navigateToNextSentence;
