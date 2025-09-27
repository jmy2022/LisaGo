// 视频详情页 JavaScript 功能

// 全局变量
let currentChannelTexts = [];
let currentVideoID = '';
let currentWorkFile = '';

// 初始化页面
function initVideoDetailPage() {
    // 获取页面数据
    currentVideoID = document.getElementById('video-id').value;
    currentWorkFile = document.getElementById('current-work-file').value;
    
    // 从页面获取频道文本数据
    const channelTextsElement = document.getElementById('channel-texts-data');
    if (channelTextsElement) {
        try {
            currentChannelTexts = JSON.parse(channelTextsElement.textContent);
        } catch (e) {
            console.error('解析频道文本数据失败:', e);
            currentChannelTexts = [];
        }
    }
    
    console.log('视频详情页初始化完成:', {
        videoID: currentVideoID,
        workFile: currentWorkFile,
        channelCount: currentChannelTexts.length
    });
}

// 保存频道文本数据
async function saveChannelTexts() {
    if (!currentVideoID || currentChannelTexts.length === 0) {
        showMessage('没有可保存的数据', 'error');
        return;
    }
    
    // 显示保存中状态
    const saveButton = document.getElementById('save-button');
    const originalText = saveButton.textContent;
    saveButton.textContent = '保存中...';
    saveButton.disabled = true;
    
    try {
        const response = await fetch('/admin/api/video/channel-texts/save', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                video_id: currentVideoID,
                work_file: currentWorkFile,
                channel_texts: currentChannelTexts
            })
        });
        
        const result = await response.json();
        
        if (result.success) {
            showMessage('保存成功！新文件: ' + result.data.work_file, 'success');
            
            // 更新当前工作文件
            currentWorkFile = result.data.work_file;
            document.getElementById('current-work-file').value = currentWorkFile;
            
            // 更新页面URL，但不刷新页面
            const url = new URL(window.location);
            url.searchParams.set('workFile', currentWorkFile);
            window.history.pushState({}, '', url);
            
            // 更新工作文件列表
            updateWorkFileList(result.data.work_file);
            
        } else {
            showMessage('保存失败: ' + result.message, 'error');
        }
    } catch (error) {
        console.error('保存失败:', error);
        showMessage('保存失败: ' + error.message, 'error');
    } finally {
        // 恢复按钮状态
        saveButton.textContent = originalText;
        saveButton.disabled = false;
    }
}


// 显示消息提示
function showMessage(message, type = 'info') {
    const alertDiv = document.createElement('div');
    alertDiv.className = `alert alert-${type} alert-dismissible`;
    alertDiv.innerHTML = `
        <span>${message}</span>
        <button type="button" class="btn-close" onclick="this.parentElement.remove()"></button>
    `;
    
    const container = document.querySelector('.container') || document.body;
    container.insertBefore(alertDiv, container.firstChild);
    
    // 5秒后自动移除
    setTimeout(() => {
        if (alertDiv.parentElement) {
            alertDiv.remove();
        }
    }, 5000);
}

// 编辑句子文本
function editSentenceText(sentenceId, channelIndex, sentenceIndex) {
    const sentenceElement = document.getElementById(`sentence-${sentenceId}`);
    if (!sentenceElement) return;
    
    const textElement = sentenceElement.querySelector('.sentence-text');
    const currentText = textElement.textContent;
    
    // 创建编辑输入框
    const input = document.createElement('input');
    input.type = 'text';
    input.className = 'input input-bordered w-full';
    input.value = currentText;
    
    // 替换文本元素
    textElement.style.display = 'none';
    sentenceElement.insertBefore(input, textElement);
    input.focus();
    
    // 处理保存和取消
    function saveEdit() {
        const newText = input.value.trim();
        if (newText !== currentText) {
            // 更新内存中的数据
            if (currentChannelTexts[channelIndex] && 
                currentChannelTexts[channelIndex].Sentences[sentenceIndex]) {
                currentChannelTexts[channelIndex].Sentences[sentenceIndex].Text = newText;
                
                // 更新显示
                textElement.textContent = newText;
                showMessage('句子已更新', 'success');
            }
        }
        
        // 恢复显示
        input.remove();
        textElement.style.display = '';
    }
    
    function cancelEdit() {
        input.remove();
        textElement.style.display = '';
    }
    
    // 绑定事件
    input.addEventListener('blur', saveEdit);
    input.addEventListener('keydown', function(e) {
        if (e.key === 'Enter') {
            saveEdit();
        } else if (e.key === 'Escape') {
            cancelEdit();
        }
    });
}

// 编辑单词翻译
function editWordTranslation(wordElement, channelIndex, sentenceIndex, wordIndex, innerWordIndex) {
    const currentTranslation = wordElement.getAttribute('data-translation') || '';
    
    // 创建编辑输入框
    const input = document.createElement('input');
    input.type = 'text';
    input.className = 'input input-xs input-bordered';
    input.value = currentTranslation;
    input.style.width = '100px';
    
    // 替换单词元素
    const originalText = wordElement.textContent;
    wordElement.textContent = '';
    wordElement.appendChild(input);
    input.focus();
    
    // 处理保存和取消
    function saveEdit() {
        const newTranslation = input.value.trim();
        if (newTranslation !== currentTranslation) {
            // 更新内存中的数据
            if (currentChannelTexts[channelIndex] && 
                currentChannelTexts[channelIndex].Sentences[sentenceIndex] &&
                currentChannelTexts[channelIndex].Sentences[sentenceIndex].MyWords[wordIndex] &&
                currentChannelTexts[channelIndex].Sentences[sentenceIndex].MyWords[wordIndex].InnerWords[innerWordIndex]) {
                
                currentChannelTexts[channelIndex].Sentences[sentenceIndex].MyWords[wordIndex].InnerWords[innerWordIndex].Translation = newTranslation;
                
                // 更新显示
                wordElement.textContent = originalText;
                wordElement.setAttribute('data-translation', newTranslation);
                if (newTranslation) {
                    wordElement.title = newTranslation;
                }
                showMessage('翻译已更新', 'success');
            }
        } else {
            wordElement.textContent = originalText;
        }
    }
    
    function cancelEdit() {
        wordElement.textContent = originalText;
    }
    
    // 绑定事件
    input.addEventListener('blur', saveEdit);
    input.addEventListener('keydown', function(e) {
        if (e.key === 'Enter') {
            saveEdit();
        } else if (e.key === 'Escape') {
            cancelEdit();
        }
    });
}



// 页面加载完成后的初始化
document.addEventListener('DOMContentLoaded', function() {
    initVideoDetailPage();
    
    // 绑定保存按钮事件
    const saveButton = document.getElementById('save-button');
    if (saveButton) {
        saveButton.addEventListener('click', saveChannelTexts);
    }
    
    
    console.log('视频详情页 JavaScript 加载完成');
});
