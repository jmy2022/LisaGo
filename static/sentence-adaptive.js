// 句子调整页面的 JavaScript 功能

// 全局配置数据
let sentenceConfig = {};

// 全局音频管理器
const AudioManager = {
    currentAudio: null,
    currentTimeoutId: null,
    currentPlayingButton: null,
    
    // 停止当前播放
    stopCurrent() {
        if (this.currentAudio) {
            this.currentAudio.pause();
            this.currentAudio.currentTime = 0;
            this.currentAudio = null;
        }
        
        if (this.currentTimeoutId) {
            clearTimeout(this.currentTimeoutId);
            this.currentTimeoutId = null;
        }
        
        // 恢复按钮状态
        if (this.currentPlayingButton) {
            this.resetButtonState(this.currentPlayingButton);
            this.currentPlayingButton = null;
        }
    },
    
    // 播放音频片段
    playSegment(startTime, duration, buttonElement = null, description = '') {
        // 停止当前播放
        this.stopCurrent();
        
        console.log('音频URL检查:', sentenceConfig.audioUrl);
        
        if (!sentenceConfig.audioUrl || sentenceConfig.audioUrl === '' || sentenceConfig.audioUrl === 'undefined') {
            showToast('音频文件不可用: ' + (sentenceConfig.audioUrl || '未设置'), 'error');
            console.log('音频URL为空或未定义');
            return;
        }
        
        console.log('音频URL有效，开始播放');
        
        // 创建新的音频实例
        this.currentAudio = new Audio(sentenceConfig.audioUrl);
        this.currentPlayingButton = buttonElement;
        
        // 设置按钮播放状态
        if (buttonElement) {
            this.setPlayingState(buttonElement);
        }
        
        this.currentAudio.currentTime = startTime / 1000; // 转换为秒
        this.currentAudio.play();
        
        // 设置播放结束时间
        const endTime = (startTime + duration) / 1000;
        
        const checkTime = () => {
            if (this.currentAudio && this.currentAudio.currentTime >= endTime) {
                this.stopCurrent();
            }
        };
        
        this.currentAudio.addEventListener('timeupdate', checkTime);
        
        // 设置最大播放时间保护
        this.currentTimeoutId = setTimeout(() => {
            this.stopCurrent();
        }, duration + 1000);
        
        // 播放结束或错误时清理
        this.currentAudio.addEventListener('ended', () => {
            this.stopCurrent();
        });
        
        this.currentAudio.addEventListener('error', () => {
            this.stopCurrent();
            showToast('音频播放失败', 'error');
        });
        
        if (description) {
            showToast(description, 'info');
        }
    },
    
    // 设置按钮为播放状态
    setPlayingState(element) {
        if (!element) return;
        
        // 处理播放按钮
        if (element.tagName === 'BUTTON') {
            const icon = element.querySelector('i');
            if (icon) {
                icon.className = 'fas fa-stop mr-1';
            }
            element.classList.add('btn-active');
            element.title = '点击停止播放';
        }
        // 处理单词元素
        else if (element.classList.contains('word-item')) {
            element.classList.add('bg-warning', 'border-warning', 'text-warning-content');
            element.classList.remove('bg-white', 'hover:bg-blue-100', 'border-blue-300');
            const originalTitle = element.title;
            element.setAttribute('data-original-title', originalTitle);
            element.title = '正在播放单词...';
        }
    },
    
    // 重置按钮状态
    resetButtonState(element) {
        if (!element) return;
        
        // 处理播放按钮
        if (element.tagName === 'BUTTON') {
            const icon = element.querySelector('i');
            if (icon) {
                icon.className = 'fas fa-play mr-1';
            }
            element.classList.remove('btn-active');
            
            // 恢复原始title
            if (element.id === 'playCurrentBtn') {
                element.title = '播放当前句子 (空格键)';
            } else if (element.id === 'playPrevBtn') {
                element.title = '播放上一句 (Ctrl+← 键)';
            } else if (element.id === 'playNextBtn') {
                element.title = '播放下一句 (Ctrl+→ 键)';
            } else if (element.id === 'playWordBtn') {
                element.title = '播放当前选中单词';
            }
        }
        // 处理单词元素
        else if (element.classList.contains('word-item')) {
            element.classList.remove('bg-warning', 'border-warning', 'text-warning-content');
            element.classList.add('bg-white', 'hover:bg-blue-100', 'border-blue-300');
            const originalTitle = element.getAttribute('data-original-title');
            if (originalTitle) {
                element.title = originalTitle;
                element.removeAttribute('data-original-title');
            }
        }
    },
    
    // 检查是否正在播放
    isPlaying() {
        return this.currentAudio && !this.currentAudio.paused;
    }
};

// 单词选择功能 - 全局函数
function selectWord(wordId, offset, duration) {
    console.log('选择单词:', wordId, '偏移:', offset, '持续:', duration);
    
    // 显示单词播放按钮并设置数据
    const playWordBtn = document.getElementById('playWordBtn');
    if (playWordBtn && offset !== undefined && duration !== undefined) {
        playWordBtn.classList.remove('hidden');
        playWordBtn.setAttribute('data-word-offset', offset);
        playWordBtn.setAttribute('data-word-duration', duration);
        playWordBtn.setAttribute('data-word-id', wordId);
    }
    
    // 注释掉自动播放，改为通过播放按钮控制
    // if (offset !== undefined && duration !== undefined) {
    //     // 找到对应的单词元素
    //     const wordElement = document.querySelector(`[data-word-id="${wordId}"]`);
    //     playWordAudio(offset, duration, wordElement);
    // }
    
    // 隐藏未选中单词时的提示
    const noWordSelected = document.getElementById('no-word-selected');
    const wordDetailsContainer = document.getElementById('word-details-container');
    
    // 隐藏所有单词详情卡片
    const wordDetailCards = document.querySelectorAll('.word-detail-card');
    console.log('找到的单词详情卡片数量:', wordDetailCards.length); // 调试日志
    wordDetailCards.forEach((card, index) => {
        console.log('卡片', index, '的data-word-id:', card.getAttribute('data-word-id')); // 调试日志
        card.style.display = 'none';
    });
    
    // 显示选中的单词详情卡片
    const selectedCard = document.querySelector('.word-detail-card[data-word-id="' + wordId + '"]');
    console.log('选中的卡片:', selectedCard); // 调试日志
    console.log('查找的wordId:', wordId); // 调试日志
    
    if (selectedCard) {
        selectedCard.style.display = 'block';
        noWordSelected.style.display = 'none';
        wordDetailsContainer.classList.remove('hidden');
        
        // 更新单词列表的选中状态
        const wordItems = document.querySelectorAll('.word-item');
        wordItems.forEach(item => {
            item.classList.remove('bg-blue-100', 'border-blue-300', 'ring-2', 'ring-blue-200');
            item.classList.add('bg-gray-50', 'border-gray-200');
        });
        
        // 高亮选中的单词项
        const selectedItem = document.querySelector(`.word-item[data-word-id="${wordId}"]`);
        if (selectedItem) {
            selectedItem.classList.remove('bg-gray-50', 'border-gray-200');
            selectedItem.classList.add('bg-blue-100', 'border-blue-300', 'ring-2', 'ring-blue-200');
        }
        
        console.log('单词详情已显示'); // 调试日志
    } else {
        console.error('未找到对应的单词详情卡片'); // 调试日志
    }
}

// 导航函数
function navigateToPreviousSentence() {
    const prevLink = document.querySelector('a[href*="/admin/sentence/adaptive/"][title*="上一句"]');
    if (prevLink && !prevLink.classList.contains('btn-disabled')) {
        window.location.href = prevLink.href;
    } else {
        showToast('没有上一句', 'warning');
    }
}

function navigateToNextSentence() {
    const nextLink = document.querySelector('a[href*="/admin/sentence/adaptive/"][title*="下一句"]');
    if (nextLink && !nextLink.classList.contains('btn-disabled')) {
        window.location.href = nextLink.href;
    } else {
        showToast('没有下一句', 'warning');
    }
}


// 显示提示消息
function showToast(message, type = 'info') {
    const toast = document.createElement('div');
    toast.className = `toast toast-top toast-end z-50`;
    
    const alertClass = type === 'success' ? 'alert-success' : 
                      type === 'error' ? 'alert-error' : 
                      type === 'warning' ? 'alert-warning' :
                      'alert-info';
    
    toast.innerHTML = `
        <div class="alert ${alertClass}">
            <span>${message}</span>
        </div>
    `;
    
    document.body.appendChild(toast);
    
    // 3秒后自动移除
    setTimeout(() => {
        toast.style.opacity = '0';
        setTimeout(() => {
            if (toast.parentNode) {
                toast.parentNode.removeChild(toast);
            }
        }, 300);
    }, 3000);
}

// InnerWord编辑相关函数
let currentEditingInnerWordId = null;

function openEditInnerWordModal(innerWordId, word, translation, confidence, counter, dictId) {
    currentEditingInnerWordId = innerWordId;
    
    // 填充表单数据
    document.getElementById('editWord').value = word || '';
    document.getElementById('editTranslation').value = translation || '';
    document.getElementById('editConfidence').value = confidence ? (parseFloat(confidence) * 100).toFixed(1) : '';
    document.getElementById('editCounter').value = counter || '';
    document.getElementById('editDictId').value = dictId || '';
    
    // 显示模态框
    document.getElementById('editInnerWordModal').classList.add('modal-open');
}

function closeEditInnerWordModal() {
    document.getElementById('editInnerWordModal').classList.remove('modal-open');
    currentEditingInnerWordId = null;
    
    // 清空表单
    document.getElementById('editInnerWordForm').reset();
}

function saveInnerWord() {
    if (!currentEditingInnerWordId) {
        showToast('错误：未找到要编辑的单词ID', 'error');
        return;
    }
    
    const formData = {
        word: document.getElementById('editWord').value.trim(),
        translation: document.getElementById('editTranslation').value.trim(),
        confidence: parseFloat(document.getElementById('editConfidence').value) / 100,
        counter: parseInt(document.getElementById('editCounter').value),
        dict_id: document.getElementById('editDictId').value ? parseInt(document.getElementById('editDictId').value) : null
    };
    
    // 验证数据
    if (!formData.word) {
        showToast('单词内容不能为空', 'error');
        return;
    }
    
    if (isNaN(formData.confidence) || formData.confidence < 0 || formData.confidence > 1) {
        showToast('置信度必须在0-100之间', 'error');
        return;
    }
    
    if (isNaN(formData.counter) || formData.counter < 1) {
        showToast('出现次数必须大于0', 'error');
        return;
    }
    
    // 发送更新请求
    fetch(`/admin/api/inner-word/${currentEditingInnerWordId}`, {
        method: 'PUT',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(formData)
    })
    .then(response => response.json())
    .then(data => {
        if (data.success) {
            showToast('单词更新成功', 'success');
            closeEditInnerWordModal();
            // 恢复自动刷新
            setTimeout(() => {
                window.location.reload();
            }, 1000);
        } else {
            showToast('更新失败: ' + (data.message || '未知错误'), 'error');
        }
    })
    .catch(error => {
        console.error('更新单词时出错:', error);
        showToast('更新失败，请重试', 'error');
    });
}

// MyWord编辑相关函数
let currentEditingMyWordId = null;

function openEditMyWordModal(myWordId, displayText, keyword, offset, duration) {
    currentEditingMyWordId = myWordId;
    
    // 填充表单数据
    document.getElementById('editDisplayText').value = displayText || '';
    document.getElementById('editKeyword').checked = keyword || false;
    document.getElementById('editOffset').value = offset || '';
    document.getElementById('editDuration').value = duration || '';
    
    // 显示模态框
    document.getElementById('editMyWordModal').classList.add('modal-open');
}

function closeEditMyWordModal() {
    document.getElementById('editMyWordModal').classList.remove('modal-open');
    currentEditingMyWordId = null;
    
    // 清空表单
    document.getElementById('editMyWordForm').reset();
}

function saveMyWord() {
    if (!currentEditingMyWordId) {
        showToast('错误：未找到要编辑的单词ID', 'error');
        return;
    }
    
    const formData = {
        display_text: document.getElementById('editDisplayText').value.trim(),
        keyword: document.getElementById('editKeyword').checked,
        offset: parseInt(document.getElementById('editOffset').value),
        duration: parseInt(document.getElementById('editDuration').value)
    };
    
    // 验证数据
    if (!formData.display_text) {
        showToast('显示文本不能为空', 'error');
        return;
    }
    
    if (isNaN(formData.offset) || formData.offset < 0) {
        showToast('偏移时间必须大于等于0', 'error');
        return;
    }
    
    if (isNaN(formData.duration) || formData.duration < 0) {
        showToast('持续时间必须大于等于0', 'error');
        return;
    }
    
    // 发送更新请求
    fetch(`/admin/api/myword/${currentEditingMyWordId}`, {
        method: 'PUT',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(formData)
    })
    .then(response => response.json())
    .then(data => {
        if (data.success) {
            showToast('显示词更新成功', 'success');
            closeEditMyWordModal();
            // 恢复自动刷新
            setTimeout(() => {
                window.location.reload();
            }, 1000);
        } else {
            showToast('更新失败: ' + (data.message || '未知错误'), 'error');
        }
    })
    .catch(error => {
        console.error('更新显示词时出错:', error);
        showToast('更新失败，请重试', 'error');
    });
}

// 拖拽功能实现
function initializeDragAndDrop() {
    // 为所有可拖拽的单词添加事件监听器
    const draggableWords = document.querySelectorAll('[draggable="true"]');
    const dropZones = document.querySelectorAll('.drop-zone');
    
    draggableWords.forEach(word => {
        word.addEventListener('dragstart', handleDragStart);
        word.addEventListener('dragend', handleDragEnd);
    });
    
    // 为所有拖拽目标区域添加事件监听器
    dropZones.forEach(zone => {
        zone.addEventListener('dragover', handleDragOver);
        zone.addEventListener('drop', handleDrop);
        zone.addEventListener('dragenter', handleDragEnter);
        zone.addEventListener('dragleave', handleDragLeave);
    });
}

function handleDragStart(e) {
    const word = e.target;
    const wordId = word.getAttribute('data-word-id');
    const sentenceId = word.getAttribute('data-sentence-id');
    const sentenceType = word.getAttribute('data-sentence-type');
    
    const dragData = {
        wordId: wordId,
        sentenceId: sentenceId,
        sentenceType: sentenceType,
        wordText: word.textContent.trim()
    };
    
    // 设置拖拽数据
    e.dataTransfer.setData('text/plain', JSON.stringify(dragData));
    
    // 设置拖拽效果
    e.dataTransfer.effectAllowed = 'move';
    
    // 添加拖拽样式
    word.classList.add('dragging');
    
    // 显示拖拽提示
    showToast('拖拽单词到目标位置', 'info');
}

function handleDragEnd(e) {
    const word = e.target;
    word.classList.remove('dragging');
    
    // 移除所有拖拽目标的高亮
    const dropZones = document.querySelectorAll('.drop-zone');
    dropZones.forEach(zone => {
        zone.classList.remove('drag-over');
    });
}

function handleDragOver(e) {
    e.preventDefault();
    
    // 检查拖拽限制条件
    const dragData = e.dataTransfer.getData('text/plain');
    if (dragData) {
        try {
            const { sentenceType, wordId } = JSON.parse(dragData);
            const dropZoneId = e.currentTarget.getAttribute('id');
            
            // 检查是否是当前句子的最后一个词拖拽到上一句区域（禁止）
            if (sentenceType === 'current' && dropZoneId === 'prev-sentence-drop-zone') {
                const currentSentenceContainer = document.getElementById('current-sentence-container');
                const currentWords = currentSentenceContainer.querySelectorAll('.word-item');
                const draggedWord = currentSentenceContainer.querySelector(`[data-word-id="${wordId}"]`);
                const isLastWord = draggedWord && draggedWord.classList.contains('current-last-word');
                
                if (isLastWord) {
                    // 设置禁止拖拽效果
                    e.dataTransfer.dropEffect = 'none';
                    return;
                }
            }
            
            // 上一句的最后一个词拖拽到当前句子区域（允许）
            if (sentenceType === 'prev' && dropZoneId === 'current-sentence-container') {
                e.dataTransfer.dropEffect = 'move';
                return;
            }
            
            // 下一句的第一个词拖拽到当前句子区域（允许）
            if (sentenceType === 'next' && dropZoneId === 'current-sentence-container') {
                e.dataTransfer.dropEffect = 'move';
                return;
            }
        } catch (error) {
            // 如果解析失败，继续正常处理
        }
    }
    
    e.dataTransfer.dropEffect = 'move';
}

function handleDragEnter(e) {
    e.preventDefault();
    const container = e.currentTarget;
    
    // 检查拖拽限制条件
    const dragData = e.dataTransfer.getData('text/plain');
    if (dragData) {
        try {
            const { sentenceType, wordId } = JSON.parse(dragData);
            const dropZoneId = container.getAttribute('id');
            
            // 检查是否是当前句子的最后一个词拖拽到上一句区域（禁止）
            if (sentenceType === 'current' && dropZoneId === 'prev-sentence-drop-zone') {
                const currentSentenceContainer = document.getElementById('current-sentence-container');
                const draggedWord = currentSentenceContainer.querySelector(`[data-word-id="${wordId}"]`);
                const isLastWord = draggedWord && draggedWord.classList.contains('current-last-word');
                
                if (isLastWord) {
                    // 不添加drag-over样式，表示不允许拖拽
                    return;
                }
            }
            
            // 上一句的最后一个词拖拽到当前句子区域（允许）
            if (sentenceType === 'prev' && dropZoneId === 'current-sentence-container') {
                container.classList.add('drag-over');
                return;
            }
            
            // 下一句的第一个词拖拽到当前句子区域（允许）
            if (sentenceType === 'next' && dropZoneId === 'current-sentence-container') {
                container.classList.add('drag-over');
                return;
            }
        } catch (error) {
            // 如果解析失败，继续正常处理
        }
    }
    
    container.classList.add('drag-over');
}

function handleDragLeave(e) {
    const container = e.currentTarget;
    // 只有当鼠标真正离开容器时才移除高亮
    if (!container.contains(e.relatedTarget)) {
        container.classList.remove('drag-over');
    }
}

function handleDrop(e) {
    e.preventDefault();
    const dropZone = e.currentTarget;
    dropZone.classList.remove('drag-over');
    
    try {
        const dragData = JSON.parse(e.dataTransfer.getData('text/plain'));
        const { wordId, sentenceId, sentenceType, wordText } = dragData;
        
        // 获取拖拽目标区域信息
        const dropZoneType = dropZone.getAttribute('data-sentence-type');
        const dropZoneId = dropZone.getAttribute('id');
        
        // 确定拖拽操作类型
        let operation = '';
        
        if (sentenceType === 'prev' && dropZoneId === 'current-sentence-container') {
            // 上一句的最后一个词拖拽到当前句子开头
            operation = 'move-to-current-start';
        } else if (sentenceType === 'next' && dropZoneId === 'current-sentence-container') {
            // 下一句的第一个词拖拽到当前句子末尾
            operation = 'move-to-current-end';
        } else if (sentenceType === 'current-first' && dropZoneId === 'prev-sentence-drop-zone') {
            // 当前句子的首词拖拽到上一句末尾
            operation = 'move-to-prev-end';
        } else if (sentenceType === 'current-last' && dropZoneId === 'next-sentence-drop-zone') {
            // 当前句子的尾词拖拽到下一句开头
            operation = 'move-to-next-start';
        } else if (sentenceType === 'current-first' && dropZoneId === 'next-sentence-drop-zone') {
            // 首词不能拖拽到下一句
            showToast('当前句子的首词只能拖拽到上一句末尾', 'warning');
            return;
        } else if (sentenceType === 'current-last' && dropZoneId === 'prev-sentence-drop-zone') {
            // 尾词不能拖拽到上一句
            showToast('当前句子的尾词只能拖拽到下一句开头', 'warning');
            return;
        } else if (sentenceType === 'current' && (dropZoneId === 'prev-sentence-drop-zone' || dropZoneId === 'next-sentence-drop-zone')) {
            // 中间的词不能拖拽到其他句子
            showToast('只有句子的首词或尾词才能拖拽到其他句子', 'warning');
            return;
        }
        
        if (operation) {
            performWordMove(operation, wordId, sentenceId, wordText);
        } else {
            showToast('无法在此位置放置单词', 'warning');
        }
        
    } catch (error) {
        console.error('拖拽数据处理错误:', error);
        showToast('拖拽操作失败', 'error');
    }
}

function performWordMove(operation, wordId, sentenceId, wordText) {
    const operationMessages = {
        'move-to-current-start': '将单词移动到当前句子开头',
        'move-to-current-end': '将单词移动到当前句子末尾',
        'move-to-prev-end': '将单词移动到上一句末尾',
        'move-to-next-start': '将单词移动到下一句开头'
    };
    
    const message = operationMessages[operation] || '移动单词';
    
    if (confirm(`确定要${message}吗？`)) {
        // 显示加载状态
        showToast('正在移动单词...', 'info');

        // 根据操作类型调用相应的API
        let apiUrl = '';
        let requestData = {
            word_id: wordId,
            sentence_id: sentenceId
        };
        
        switch (operation) {
            case 'move-to-current-start':
                apiUrl = '/admin/api/sentence/move-word-to-current-start';
                // 对于move-to-current-start，需要传递上一句的ID和当前句子的ID
                const prevSentenceDropZone = document.getElementById('prev-sentence-drop-zone');
                const currentSentenceContainer = document.getElementById('current-sentence-container');
                const prevSentenceId = prevSentenceDropZone.getAttribute('data-sentence-id');
                const currentSentenceId = currentSentenceContainer.getAttribute('data-sentence-id');
                
                requestData = {
                    word_id: wordId,
                    prev_sentence_id: prevSentenceId,    // 上一句ID
                    current_sentence_id: currentSentenceId  // 当前句子ID
                };
                
                console.log('[DEBUG] move-to-current-start 参数:', {
                    word_id: wordId,
                    prev_sentence_id: prevSentenceId,
                    current_sentence_id: currentSentenceId
                });
                break;
            case 'move-to-current-end':
                apiUrl = '/admin/api/sentence/move-word-to-current-end';
                // 对于move-to-current-end，需要传递下一句的ID和当前句子的ID
                const nextSentenceDropZone = document.getElementById('next-sentence-drop-zone');
                const currentSentenceContainer2 = document.getElementById('current-sentence-container');
                const nextSentenceId = nextSentenceDropZone.getAttribute('data-sentence-id');
                const currentSentenceId2 = currentSentenceContainer2.getAttribute('data-sentence-id');
                
                requestData = {
                    word_id: wordId,
                    next_sentence_id: nextSentenceId,    // 下一句ID（源句子）
                    current_sentence_id: currentSentenceId2  // 当前句子ID（目标句子）
                };
                
                console.log('[DEBUG] move-to-current-end 参数:', {
                    word_id: wordId,
                    next_sentence_id: nextSentenceId,
                    current_sentence_id: currentSentenceId2
                });
                break;
            case 'move-to-prev-end':
                apiUrl = '/admin/api/sentence/move-word-to-prev';
                break;
            case 'move-to-next-start':
                apiUrl = '/admin/api/sentence/move-word-to-next';
                break;
            default:
                showToast('不支持的操作类型', 'error');
                return;
        }
        
        if (apiUrl) {
            fetch(apiUrl, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify(requestData)
            })
            .then(response => response.json())
            .then(data => {
                if (data.success) {
                    showToast('单词移动成功', 'success');
                    // 恢复自动刷新
                    setTimeout(() => {
                        window.location.reload();
                    }, 1000);
                } else {
                    // 检查是否是"没有找到下一句"的错误
                    if (data.message && data.message.includes('没有找到下一句')) {
                        // 尝试创建新句子并移动单词
                        createNextSentenceAndMoveWord(wordId, sentenceId, wordText);
                    } else {
                        showToast('移动失败: ' + (data.message || '未知错误'), 'error');
                    }
                }
            })
            .catch(error => {
                console.error('移动单词时出错:', error);
                showToast('移动失败，请重试', 'error');
            });
        }
    }
}

// 创建下一句并移动单词的函数
function createNextSentenceAndMoveWord(wordId, sentenceId, wordText) {
    showToast('没有找到下一句，正在创建新句子...', 'info');
    
    // 调用创建下一句的API
    fetch('/admin/api/sentence/create-next-sentence', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({
            current_sentence_id: sentenceId,
            word_id: wordId
        })
    })
    .then(response => response.json())
    .then(data => {
        if (data.success) {
            showToast('新句子创建成功，单词已移动', 'success');
            // 恢复自动刷新
            setTimeout(() => {
                window.location.reload();
            }, 1000);
        } else {
            showToast('创建新句子失败: ' + (data.message || '未知错误'), 'error');
        }
    })
    .catch(error => {
        console.error('创建新句子时出错:', error);
        showToast('创建新句子失败，请重试', 'error');
    });
}

// 中文翻译编辑功能
function initializeChineseTranslation() {
    const chineseDisplayDiv = document.getElementById('chineseTranslationDisplay');
    const chineseEditDiv = document.getElementById('chineseTranslationEdit');
    const chineseTextarea = document.getElementById('chineseTranslationInput');
    const saveTranslationBtn = document.getElementById('saveTranslationBtn');
    const cancelTranslationBtn = document.getElementById('cancelTranslationBtn');
    const editChineseBtn = document.getElementById('editChineseBtn');
    
    let originalChineseText = '';
    
    // 编辑按钮点击事件
    editChineseBtn.addEventListener('click', function() {
        enterChineseEditMode();
    });
    
    // 双击进入编辑模式
    chineseDisplayDiv.addEventListener('dblclick', function() {
        enterChineseEditMode();
    });
    
    // 点击进入编辑模式（如果没有翻译内容）
    chineseDisplayDiv.addEventListener('click', function() {
        if (!chineseDisplayDiv.querySelector('span').textContent.trim() || 
            chineseDisplayDiv.querySelector('span').textContent.includes('点击添加中文翻译')) {
            enterChineseEditMode();
        }
    });
    
    // 保存按钮
    saveTranslationBtn.addEventListener('click', function() {
        saveChineseTranslation();
    });
    
    // 取消按钮
    cancelTranslationBtn.addEventListener('click', function() {
        exitChineseEditMode();
    });
    
    // 回车键保存
    chineseTextarea.addEventListener('keydown', function(e) {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            saveChineseTranslation();
        }
    });
    
    // 失去焦点保存
    chineseTextarea.addEventListener('blur', function() {
        // 延迟执行，让点击保存按钮的事件先处理
        setTimeout(() => {
            if (!chineseEditDiv.classList.contains('hidden')) {
                saveChineseTranslation();
            }
        }, 100);
    });
    
    function enterChineseEditMode() {
        originalChineseText = chineseTextarea.value;
        chineseDisplayDiv.classList.add('hidden');
        chineseEditDiv.classList.remove('hidden');
        chineseTextarea.focus();
        chineseTextarea.select();
    }
    
    function exitChineseEditMode() {
        chineseTextarea.value = originalChineseText;
        chineseDisplayDiv.classList.remove('hidden');
        chineseEditDiv.classList.add('hidden');
    }
    
    function saveChineseTranslation() {
        const newText = chineseTextarea.value.trim();
        const sentenceId = chineseDisplayDiv.getAttribute('data-sentence-id');
        
        // 发送AJAX请求保存翻译
        fetch(`/admin/sentence/chinese/${sentenceId}`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                chinese: newText
            })
        })
        .then(response => response.json())
        .then(data => {
            if (data.success) {
                // 更新显示内容
                const displaySpan = chineseDisplayDiv.querySelector('span');
                if (newText) {
                    displaySpan.textContent = newText;
                    displaySpan.className = 'text-gray-800 leading-relaxed';
                } else {
                    displaySpan.textContent = '点击添加中文翻译...';
                    displaySpan.className = 'text-gray-400 italic';
                }
                
                // 退出编辑模式
                chineseDisplayDiv.classList.remove('hidden');
                chineseEditDiv.classList.add('hidden');
                
                // 显示成功提示
                showToast('翻译保存成功', 'success');
            } else {
                showToast('保存失败: ' + (data.message || '未知错误'), 'error');
            }
        })
        .catch(error => {
            console.error('保存翻译时出错:', error);
            showToast('保存失败，请重试', 'error');
        });
    }
}

// 页面初始化
document.addEventListener('DOMContentLoaded', function() {
    // 设置全局配置
    if (window.sentenceConfig) {
        sentenceConfig = window.sentenceConfig;
    }
    
    // 刷新按钮
    document.getElementById('refreshBtn').addEventListener('click', function() {
        window.location.reload();
    });
    
    // 播放按钮事件
    setupPlayButtons();
    
    // 添加键盘快捷键
    setupKeyboardShortcuts();
    
    // 初始化断句功能
    setupSplitSentenceButtons();
    
    // 初始化拖拽功能
    initializeDragAndDrop();
    
    // 初始化中文翻译功能
    initializeChineseTranslation();
    
    // 初始化：隐藏所有单词详情卡片
    const wordDetailCards = document.querySelectorAll('.word-detail-card');
    wordDetailCards.forEach(card => {
        card.style.display = 'none';
    });

    // 键盘快捷键支持
    document.addEventListener('keydown', function(e) {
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
                navigateToPreviousSentence();
                break;
            case 'ArrowRight':
                e.preventDefault();
                navigateToNextSentence();
                break;
        }
    });


    // 单词点击高亮
    document.querySelectorAll('.word-item').forEach(word => {
        word.addEventListener('click', function() {
            // 移除其他单词的高亮
            document.querySelectorAll('.word-item').forEach(w => {
                w.classList.remove('ring-2', 'ring-blue-500', 'ring-offset-2');
            });
            // 高亮当前单词
            this.classList.add('ring-2', 'ring-blue-500', 'ring-offset-2');
        });
    });

    // InnerWord编辑按钮事件
    document.querySelectorAll('.edit-inner-word-btn').forEach(btn => {
        btn.addEventListener('click', function() {
            const innerWordId = this.getAttribute('data-inner-word-id');
            const word = this.getAttribute('data-word');
            const translation = this.getAttribute('data-translation');
            const confidence = this.getAttribute('data-confidence');
            const counter = this.getAttribute('data-counter');
            const dictId = this.getAttribute('data-dict-id');
            
            openEditInnerWordModal(innerWordId, word, translation, confidence, counter, dictId);
        });
    });

    // InnerWord编辑表单提交
    document.getElementById('editInnerWordForm').addEventListener('submit', function(e) {
        e.preventDefault();
        saveInnerWord();
    });

    // MyWord编辑按钮事件
    document.querySelectorAll('.edit-myword-btn').forEach(btn => {
        btn.addEventListener('click', function() {
            const myWordId = this.getAttribute('data-myword-id');
            const displayText = this.getAttribute('data-display-text');
            const keyword = this.getAttribute('data-keyword') === 'true';
            const offset = this.getAttribute('data-offset');
            const duration = this.getAttribute('data-duration');
            
            openEditMyWordModal(myWordId, displayText, keyword, offset, duration);
        });
    });

    // MyWord编辑表单提交
    document.getElementById('editMyWordForm').addEventListener('submit', function(e) {
        e.preventDefault();
        saveMyWord();
    });
    
    console.log('selectWord函数已定义'); // 调试日志
});

// 设置播放按钮功能
function setupPlayButtons() {
    // 播放当前句子
    const playCurrentBtn = document.getElementById('playCurrentBtn');
    playCurrentBtn.addEventListener('click', function() {
        if (AudioManager.isPlaying() && AudioManager.currentPlayingButton === this) {
            // 如果当前按钮正在播放，则停止
            AudioManager.stopCurrent();
        } else if (sentenceConfig.currentSentence) {
            // 播放当前句子
            AudioManager.playSegment(
                sentenceConfig.currentSentence.offset,
                sentenceConfig.currentSentence.duration,
                this,
                '播放当前句子'
            );
        }
    });
    
    // 播放上一句
    const playPrevBtn = document.getElementById('playPrevBtn');
    if (playPrevBtn && !playPrevBtn.disabled) {
        playPrevBtn.addEventListener('click', function() {
            if (AudioManager.isPlaying() && AudioManager.currentPlayingButton === this) {
                // 如果当前按钮正在播放，则停止
                AudioManager.stopCurrent();
            } else if (sentenceConfig.prevSentence) {
                // 播放上一句
                AudioManager.playSegment(
                    sentenceConfig.prevSentence.offset,
                    sentenceConfig.prevSentence.duration,
                    this,
                    '播放上一句'
                );
            }
        });
    }
    
    // 播放下一句
    const playNextBtn = document.getElementById('playNextBtn');
    if (playNextBtn && !playNextBtn.disabled) {
        playNextBtn.addEventListener('click', function() {
            if (AudioManager.isPlaying() && AudioManager.currentPlayingButton === this) {
                // 如果当前按钮正在播放，则停止
                AudioManager.stopCurrent();
            } else if (sentenceConfig.nextSentence) {
                // 播放下一句
                AudioManager.playSegment(
                    sentenceConfig.nextSentence.offset,
                    sentenceConfig.nextSentence.duration,
                    this,
                    '播放下一句'
                );
            }
        });
    }
    
    // 播放单词按钮
    const playWordBtn = document.getElementById('playWordBtn');
    if (playWordBtn) {
        playWordBtn.addEventListener('click', function() {
            const offset = parseInt(this.getAttribute('data-word-offset'));
            const duration = parseInt(this.getAttribute('data-word-duration'));
            const wordId = this.getAttribute('data-word-id');
            
            if (offset !== undefined && duration !== undefined && wordId) {
                if (AudioManager.isPlaying() && AudioManager.currentPlayingButton === this) {
                    // 如果当前按钮正在播放，则停止
                    AudioManager.stopCurrent();
                } else {
                    // 播放单词
                    const wordElement = document.querySelector(`[data-word-id="${wordId}"]`);
                    AudioManager.playSegment(offset, duration, wordElement, '播放单词');
                    // 设置按钮为播放状态
                    AudioManager.currentPlayingButton = this;
                    AudioManager.setPlayingState(this);
                }
            }
        });
    }
}

// 播放单词音频
function playWordAudio(offset, duration, wordElement = null) {
    // 使用全局音频管理器播放单词
    AudioManager.playSegment(offset, duration, wordElement, '播放单词');
}

// 设置键盘快捷键
function setupKeyboardShortcuts() {
    document.addEventListener('keydown', function(e) {
        // ESC键停止播放
        if (e.key === 'Escape') {
            if (AudioManager.isPlaying()) {
                AudioManager.stopCurrent();
                showToast('停止播放', 'info');
            }
        }
        
        // 空格键播放/停止当前句子
        if (e.key === ' ' || e.code === 'Space') {
            // 防止页面滚动
            if (e.target.tagName !== 'INPUT' && e.target.tagName !== 'TEXTAREA') {
                e.preventDefault();
                const playCurrentBtn = document.getElementById('playCurrentBtn');
                if (playCurrentBtn) {
                    playCurrentBtn.click();
                }
            }
        }
        
        // Ctrl+← 播放上一句
        if (e.ctrlKey && e.key === 'ArrowLeft') {
            e.preventDefault();
            const playPrevBtn = document.getElementById('playPrevBtn');
            if (playPrevBtn && !playPrevBtn.disabled) {
                playPrevBtn.click();
            }
        }
        
        // Ctrl+→ 播放下一句
        if (e.ctrlKey && e.key === 'ArrowRight') {
            e.preventDefault();
            const playNextBtn = document.getElementById('playNextBtn');
            if (playNextBtn && !playNextBtn.disabled) {
                playNextBtn.click();
            }
        }
    });
}

// 设置断句按钮功能
function setupSplitSentenceButtons() {
    // 使用事件委托处理动态生成的断句按钮
    document.addEventListener('click', function(e) {
        // 处理断句按钮
        if (e.target.classList.contains('split-sentence-btn') || 
            e.target.closest('.split-sentence-btn')) {
            
            const button = e.target.classList.contains('split-sentence-btn') ? 
                          e.target : e.target.closest('.split-sentence-btn');
            
            const wordId = button.getAttribute('data-word-id');
            const wordIndex = parseInt(button.getAttribute('data-word-index'));
            const sentenceId = button.getAttribute('data-sentence-id');
            
            console.log('断句按钮被点击:', { wordId, wordIndex, sentenceId });
            
            if (confirm('确定要在此处断句吗？这将创建一个新的句子。')) {
                splitSentence(wordId, wordIndex, sentenceId);
            }
        }
        
        // 处理删除空句子按钮
        if (e.target.classList.contains('delete-empty-sentence-btn') || 
            e.target.closest('.delete-empty-sentence-btn')) {
            
            const button = e.target.classList.contains('delete-empty-sentence-btn') ? 
                          e.target : e.target.closest('.delete-empty-sentence-btn');
            
            const sentenceId = button.getAttribute('data-sentence-id');
            
            console.log('删除空句子按钮被点击:', { sentenceId });
            
            deleteEmptySentence(sentenceId);
        }
    });
}

// 执行断句操作
function splitSentence(wordId, wordIndex, sentenceId) {
    console.log('开始执行断句操作:', { wordId, wordIndex, sentenceId });
    
    showToast('正在执行断句操作...', 'info');
    
    fetch('/admin/api/sentence/split-sentence', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({
            word_id: wordId,
            word_index: wordIndex,
            sentence_id: sentenceId
        })
    })
    .then(response => {
        console.log('断句API响应状态:', response.status);
        return response.json();
    })
    .then(data => {
        console.log('断句API返回数据:', data);
        if (data.success) {
            showToast('断句成功！', 'success');
            setTimeout(() => {
                window.location.reload();
            }, 1000);
        } else {
            showToast('断句失败: ' + (data.message || '未知错误'), 'error');
        }
    })
    .catch(error => {
        console.error('断句操作出错:', error);
        showToast('断句操作失败，请重试', 'error');
    });
}

// 删除空句子
function deleteEmptySentence(sentenceId) {
    console.log('开始删除空句子:', sentenceId);
    
    if (!confirm('确定要删除这个空句子吗？')) {
        return;
    }
    
    showToast('正在删除空句子...', 'info');
    
    fetch('/admin/api/sentence/delete-empty', {
        method: 'DELETE',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({
            sentence_id: sentenceId
        })
    })
    .then(response => {
        console.log('删除空句子API响应状态:', response.status);
        return response.json();
    })
    .then(data => {
        console.log('删除空句子API返回数据:', data);
        if (data.success) {
            showToast('空句子删除成功！', 'success');
            setTimeout(() => {
                window.location.reload();
            }, 1000);
        } else {
            showToast('删除失败: ' + (data.message || '未知错误'), 'error');
        }
    })
    .catch(error => {
        console.error('删除空句子出错:', error);
        showToast('删除操作失败，请重试', 'error');
    });
}
