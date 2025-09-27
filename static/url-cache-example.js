// URL缓存功能使用示例
// 这个文件展示了如何在其他页面中集成URL缓存功能

// 示例1：在列表页面中缓存分页和筛选参数
class ListPageCache {
    constructor() {
        this.init();
    }

    init() {
        // 页面加载时恢复参数
        this.restoreParams();
        
        // 监听参数变化
        this.setupEventListeners();
    }

    restoreParams() {
        if (window.urlCacheManager) {
            window.urlCacheManager.restoreURLParams();
        }
    }

    setupEventListeners() {
        // 监听分页按钮点击
        document.querySelectorAll('.pagination-btn').forEach(btn => {
            btn.addEventListener('click', () => {
                setTimeout(() => {
                    if (window.urlCacheManager) {
                        window.urlCacheManager.saveCurrentURLParams();
                    }
                }, 100);
            });
        });

        // 监听筛选器变化
        document.querySelectorAll('.filter-select').forEach(select => {
            select.addEventListener('change', () => {
                setTimeout(() => {
                    if (window.urlCacheManager) {
                        window.urlCacheManager.saveCurrentURLParams();
                    }
                }, 100);
            });
        });
    }
}

// 示例2：在表单页面中缓存表单状态
class FormPageCache {
    constructor() {
        this.init();
    }

    init() {
        this.restoreFormState();
        this.setupFormListeners();
    }

    restoreFormState() {
        if (window.urlCacheManager) {
            window.urlCacheManager.restoreURLParams();
            
            // 从URL参数恢复表单状态
            const urlParams = new URLSearchParams(window.location.search);
            
            // 恢复输入框值
            document.querySelectorAll('input[type="text"], input[type="email"], textarea').forEach(input => {
                const paramName = input.name || input.id;
                if (paramName && urlParams.has(paramName)) {
                    input.value = urlParams.get(paramName);
                }
            });

            // 恢复选择框值
            document.querySelectorAll('select').forEach(select => {
                const paramName = select.name || select.id;
                if (paramName && urlParams.has(paramName)) {
                    select.value = urlParams.get(paramName);
                }
            });

            // 恢复复选框状态
            document.querySelectorAll('input[type="checkbox"]').forEach(checkbox => {
                const paramName = checkbox.name || checkbox.id;
                if (paramName && urlParams.has(paramName)) {
                    checkbox.checked = urlParams.get(paramName) === 'true';
                }
            });
        }
    }

    setupFormListeners() {
        // 监听表单输入变化
        document.querySelectorAll('input, select, textarea').forEach(element => {
            element.addEventListener('change', () => {
                this.updateURLFromForm();
            });

            element.addEventListener('input', () => {
                // 防抖处理
                clearTimeout(this.inputTimeout);
                this.inputTimeout = setTimeout(() => {
                    this.updateURLFromForm();
                }, 500);
            });
        });
    }

    updateURLFromForm() {
        const url = new URL(window.location.href);
        
        // 从表单元素更新URL参数
        document.querySelectorAll('input, select, textarea').forEach(element => {
            const paramName = element.name || element.id;
            if (paramName) {
                if (element.type === 'checkbox') {
                    if (element.checked) {
                        url.searchParams.set(paramName, 'true');
                    } else {
                        url.searchParams.delete(paramName);
                    }
                } else if (element.value) {
                    url.searchParams.set(paramName, element.value);
                } else {
                    url.searchParams.delete(paramName);
                }
            }
        });

        // 更新URL
        window.history.pushState({}, '', url.toString());
        
        // 保存到localStorage
        if (window.urlCacheManager) {
            window.urlCacheManager.saveCurrentURLParams();
        }
    }
}

// 示例3：在设置页面中缓存用户偏好
class SettingsPageCache {
    constructor() {
        this.init();
    }

    init() {
        this.restoreSettings();
        this.setupSettingsListeners();
    }

    restoreSettings() {
        if (window.urlCacheManager) {
            window.urlCacheManager.restoreURLParams();
        }
    }

    setupSettingsListeners() {
        // 监听设置变化
        document.querySelectorAll('.setting-toggle, .setting-select').forEach(element => {
            element.addEventListener('change', () => {
                setTimeout(() => {
                    if (window.urlCacheManager) {
                        window.urlCacheManager.saveCurrentURLParams();
                    }
                }, 100);
            });
        });
    }
}

// 示例4：在搜索页面中缓存搜索条件
class SearchPageCache {
    constructor() {
        this.init();
    }

    init() {
        this.restoreSearchParams();
        this.setupSearchListeners();
    }

    restoreSearchParams() {
        if (window.urlCacheManager) {
            window.urlCacheManager.restoreURLParams();
        }
    }

    setupSearchListeners() {
        // 监听搜索表单提交
        const searchForm = document.querySelector('#searchForm');
        if (searchForm) {
            searchForm.addEventListener('submit', (e) => {
                // 允许表单正常提交
                setTimeout(() => {
                    if (window.urlCacheManager) {
                        window.urlCacheManager.saveCurrentURLParams();
                    }
                }, 100);
            });
        }

        // 监听搜索输入框
        const searchInput = document.querySelector('#searchInput');
        if (searchInput) {
            searchInput.addEventListener('input', () => {
                clearTimeout(this.searchTimeout);
                this.searchTimeout = setTimeout(() => {
                    this.updateSearchURL();
                }, 300);
            });
        }
    }

    updateSearchURL() {
        const searchInput = document.querySelector('#searchInput');
        if (searchInput && searchInput.value) {
            const url = new URL(window.location.href);
            url.searchParams.set('q', searchInput.value);
            window.history.pushState({}, '', url.toString());
            
            if (window.urlCacheManager) {
                window.urlCacheManager.saveCurrentURLParams();
            }
        }
    }
}

// 使用示例
document.addEventListener('DOMContentLoaded', function() {
    // 根据页面类型初始化相应的缓存功能
    const pageType = document.body.dataset.pageType;
    
    switch (pageType) {
        case 'list':
            new ListPageCache();
            break;
        case 'form':
            new FormPageCache();
            break;
        case 'settings':
            new SettingsPageCache();
            break;
        case 'search':
            new SearchPageCache();
            break;
        default:
            // 默认情况下，只初始化基本的URL缓存功能
            if (window.urlCacheManager) {
                window.urlCacheManager.restoreURLParams();
            }
    }
});

// 导出类供其他模块使用
window.URLCacheExamples = {
    ListPageCache,
    FormPageCache,
    SettingsPageCache,
    SearchPageCache
}; 