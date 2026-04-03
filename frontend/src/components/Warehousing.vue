<template>
    <div class="warehousing">
        <h1>仓库管理</h1>
    </div>
</template>

<style scoped lang="scss">
.warehousing {
    height: 100vh;
    background-color: aqua;
    
    // SCSS 嵌套语法演示
    h1 {
        color: #f6f2f2;
        border: 1px solid #cb2c2c;
        
        &:hover {
            cursor: pointer;
            color: darken(#f6f2f2, 20%); // SCSS 内置颜色函数
        }
    }
}
</style>
