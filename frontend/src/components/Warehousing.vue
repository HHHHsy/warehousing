<template>
    <div class="warehousing">
        <h1>仓库管理</h1>
    </div>
</template>

<style scoped lang="scss">
@use "sass:color"; // 引入 SASS 官方内置的 color 模块

.warehousing {
    height: 100vh;
    background-color: aqua;
    
    // SCSS 嵌套语法演示
    h1 {
        color: #f6f2f2;
        border: 1px solid #cb2c2c;
        
        &:hover {
            cursor: pointer;
            // 使用新版的官方内置模块语法代替过时的 darken 函数
            color: color.adjust(#f6f2f2, $lightness: -20%); 
        }
    }
}
</style>
