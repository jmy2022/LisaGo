// URL参数缓存管理器
class URLCacheManager {
    constructor() {
        this.cacheKey = 'video_detail_url_cache';
        this.maxCacheSize = 50; // 最大缓存条目数
        this.init();
    }

    // 初始化
    init() {
        // 页面加载时恢复URL参数
        this.restoreURLParams();
        
        // 监听URL变化
        this.setupURLChangeListener();
        
        // 监听页面卸载，保存当前URL参数
        window.addEventListener('beforeunload', () => {
            this.saveCurrentURLParams();
        });
    }

    // 获取当前URL的所有参数
    getCurrentURLParams() {
        const url = new URL(window.location.href);
        const params = {};
        
        for (const [key, value] of url.searchParams.entries()) {
            params[key] = value;
        }
        
        return {
            pathname: url.pathname,
            params: params
        };
    }

    // 保存当前URL参数到localStorage
    saveCurrentURLParams() {
        try {
            const currentURL = this.getCurrentURLParams();
            const cache = this.getCache();
            
            // 生成缓存键（使用pathname作为键）
            const cacheKey = currentURL.pathname;
            
            // 更新缓存
            cache[cacheKey] = {
                params: currentURL.params,
                timestamp: Date.now()
            };
            
            // 清理过期缓存
            this.cleanupCache(cache);
            
            // 保存到localStorage
            localStorage.setItem(this.cacheKey, JSON.stringify(cache));
            
            console.log('URL参数已缓存:', cacheKey, currentURL.params);
        } catch (error) {
            console.error('保存URL参数失败:', error);
        }
    }

    // 从localStorage恢复URL参数
    restoreURLParams() {
        try {
            const currentURL = this.getCurrentURLParams();
            const cache = this.getCache();
            const cacheKey = currentURL.pathname;
            
            // 检查是否有缓存的参数
            if (cache[cacheKey] && cache[cacheKey].params) {
                const cachedParams = cache[cacheKey].params;
                const url = new URL(window.location.href);
                let hasChanges = false;
                
                // 应用缓存的参数
                for (const [key, value] of Object.entries(cachedParams)) {
                    if (url.searchParams.get(key) !== value) {
                        url.searchParams.set(key, value);
                        hasChanges = true;
                    }
                }
                
                // 如果有变化，更新URL
                if (hasChanges) {
                    window.history.replaceState({}, '', url.toString());
                    console.log('已恢复缓存的URL参数:', cachedParams);
                    
                    // 触发自定义事件，通知其他组件URL已更新
                    window.dispatchEvent(new CustomEvent('urlParamsRestored', {
                        detail: { params: cachedParams }
                    }));
                }
            }
        } catch (error) {
            console.error('恢复URL参数失败:', error);
        }
    }

    // 获取缓存数据
    getCache() {
        try {
            const cached = localStorage.getItem(this.cacheKey);
            return cached ? JSON.parse(cached) : {};
        } catch (error) {
            console.error('读取缓存失败:', error);
            return {};
        }
    }

    // 清理过期缓存
    cleanupCache(cache) {
        const now = Date.now();
        const maxAge = 7 * 24 * 60 * 60 * 1000; // 7天过期
        
        // 删除过期条目
        for (const key in cache) {
            if (cache[key].timestamp && (now - cache[key].timestamp) > maxAge) {
                delete cache[key];
            }
        }
        
        // 如果缓存条目过多，删除最旧的
        const entries = Object.entries(cache);
        if (entries.length > this.maxCacheSize) {
            entries.sort((a, b) => a[1].timestamp - b[1].timestamp);
            const toDelete = entries.slice(0, entries.length - this.maxCacheSize);
            toDelete.forEach(([key]) => delete cache[key]);
        }
    }

    // 设置URL变化监听器
    setupURLChangeListener() {
        // 监听popstate事件（浏览器前进后退）
        window.addEventListener('popstate', () => {
            setTimeout(() => {
                this.restoreURLParams();
            }, 100);
        });
        
        // 监听pushstate和replacestate事件
        const originalPushState = history.pushState;
        const originalReplaceState = history.replaceState;
        
        history.pushState = function(...args) {
            originalPushState.apply(history, args);
            setTimeout(() => {
                window.urlCacheManager.restoreURLParams();
            }, 100);
        };
        
        history.replaceState = function(...args) {
            originalReplaceState.apply(history, args);
            setTimeout(() => {
                window.urlCacheManager.restoreURLParams();
            }, 100);
        };
    }

    // 手动保存指定URL的参数
    saveURLParams(pathname, params) {
        try {
            const cache = this.getCache();
            cache[pathname] = {
                params: params,
                timestamp: Date.now()
            };
            
            this.cleanupCache(cache);
            localStorage.setItem(this.cacheKey, JSON.stringify(cache));
            
            console.log('手动保存URL参数:', pathname, params);
        } catch (error) {
            console.error('手动保存URL参数失败:', error);
        }
    }

    // 清除指定URL的缓存
    clearURLCache(pathname) {
        try {
            const cache = this.getCache();
            delete cache[pathname];
            localStorage.setItem(this.cacheKey, JSON.stringify(cache));
            
            console.log('已清除URL缓存:', pathname);
        } catch (error) {
            console.error('清除URL缓存失败:', error);
        }
    }

    // 清除所有缓存
    clearAllCache() {
        try {
            localStorage.removeItem(this.cacheKey);
            console.log('已清除所有URL缓存');
        } catch (error) {
            console.error('清除所有缓存失败:', error);
        }
    }

    // 获取缓存统计信息
    getCacheStats() {
        try {
            const cache = this.getCache();
            const entries = Object.entries(cache);
            
            return {
                totalEntries: entries.length,
                entries: entries.map(([pathname, data]) => ({
                    pathname: pathname,
                    params: data.params,
                    timestamp: data.timestamp,
                    age: Date.now() - data.timestamp
                }))
            };
        } catch (error) {
            console.error('获取缓存统计失败:', error);
            return { totalEntries: 0, entries: [] };
        }
    }
}

// 创建全局实例
window.urlCacheManager = new URLCacheManager();

// 暴露一些实用函数
window.URLCacheUtils = {
    // 保存当前URL参数
    saveCurrent: () => window.urlCacheManager.saveCurrentURLParams(),
    
    // 恢复URL参数
    restore: () => window.urlCacheManager.restoreURLParams(),
    
    // 清除当前URL缓存
    clearCurrent: () => {
        const currentURL = window.urlCacheManager.getCurrentURLParams();
        window.urlCacheManager.clearURLCache(currentURL.pathname);
    },
    
    // 清除所有缓存
    clearAll: () => window.urlCacheManager.clearAllCache(),
    
    // 获取统计信息
    getStats: () => window.urlCacheManager.getCacheStats(),
    
    // 手动保存指定URL参数
    saveURL: (pathname, params) => window.urlCacheManager.saveURLParams(pathname, params)
}; 