import { PromptTemplate } from './prompt-organizer.types';

// 内置模板（用户可见，点击后替换当前槽位的 finalPrompt）
// 占位符：{productName} {keyFeatures} {style}
export const PROMPT_TEMPLATES: PromptTemplate[] = [
  // ===== 使用场景 =====
  {
    id: 'scene-home',
    category: 'SCENE',
    name: '居家生活',
    preview: '{productName} 摆放在温馨的居家环境中...',
    body: '{productName} 摆放在温馨的居家环境中，背景为现代简约客厅一角；自然柔和的暖光从左侧窗台射入，浅木色茶几，绿植点缀；突出{keyFeatures}；{style}；超高细节，1688 商详图，主体占比 60% 以上',
  },
  {
    id: 'scene-daily',
    category: 'SCENE',
    name: '日常使用',
    preview: '{productName} 在真实日常使用场景中...',
    body: '{productName} 在真实日常使用场景中，主体自然放置在桌面上，背景虚化但可识别生活感（咖啡杯、笔记本、钥匙等）；{keyFeatures}清晰可辨；{style}；生活化氛围感，1688 商详图，超写实摄影',
  },
  {
    id: 'scene-restaurant',
    category: 'SCENE',
    name: '餐厅饭店',
    preview: '{productName} 陈列在精致餐厅桌面...',
    body: '{productName} 陈列在精致餐厅桌面，主餐具（瓷盘、银餐具、玻璃杯）作为搭配，背景虚化但呈现餐厅暖黄灯光氛围；{keyFeatures} 醒目；{style}；商业餐饮摄影质感，1688 商详图',
  },
  {
    id: 'scene-bedroom',
    category: 'SCENE',
    name: '卧室宿舍',
    preview: '{productName} 摆放在卧室或宿舍...',
    body: '{productName} 摆放在卧室或大学宿舍的床铺/书桌一角，床品或书本作为背景元素；暖色台灯光线；{keyFeatures} 突出；{style}；温馨舒适氛围，1688 商详图',
  },
  {
    id: 'scene-outdoor',
    category: 'SCENE',
    name: '户外活动',
    preview: '{productName} 在户外场景中...',
    body: '{productName} 在户外场景中（露营草地/城市街角/阳光下台阶），自然日光，天空柔和；{keyFeatures} 在强光下仍清晰；{style}；明亮动感，1688 商详图',
  },
  {
    id: 'scene-office',
    category: 'SCENE',
    name: '办公场景',
    preview: '{productName} 摆放在现代办公桌上...',
    body: '{productName} 摆放在现代办公桌上，背景为简洁办公环境（笔记本、文件、绿植），柔和日光或台灯照明；{keyFeatures} 清晰；{style}；专业简洁风格，1688 商详图',
  },

  // ===== 产品图类型 =====
  {
    id: 'type-white-bg',
    category: 'PRODUCT_TYPE',
    name: '白底主图',
    preview: '{productName} 居中，纯白背景...',
    body: '{productName} 居中，纯白背景（#FFFFFF），无任何阴影与倒影，边缘清晰锐利，主体占比 80%；{keyFeatures} 自然呈现；{style}；标准 1688 白底主图，1:1 方形构图',
  },
  {
    id: 'type-detail',
    category: 'PRODUCT_TYPE',
    name: '细节特写',
    preview: '{productName} 关键细节微距特写...',
    body: '{productName} 关键细节微距特写，景深极浅，焦点在{keyFeatures}部位；浅景深背景虚化；{style}；8K 细节纹理，可清楚看到材质与工艺',
  },
  {
    id: 'type-45',
    category: 'PRODUCT_TYPE',
    name: '45 度角',
    preview: '{productName} 45 度角俯视构图...',
    body: '{productName} 45 度角俯视构图，主体立体感强，可见顶面与侧面，柔和顶光；{keyFeatures} 立体呈现；{style}；产品摄影棚拍，1688 商详图',
  },
  {
    id: 'type-size',
    category: 'PRODUCT_TYPE',
    name: '尺寸对比',
    preview: '{productName} 与常见参照物并排...',
    body: '{productName} 与常见参照物（硬币/A4 纸/iphone）并排摆放，比例直观；俯拍平视；{keyFeatures} 不被遮挡；{style}；信息图风格，1688 尺寸对比图',
  },
  {
    id: 'type-sellpoint',
    category: 'PRODUCT_TYPE',
    name: '卖点展示',
    preview: '{productName} 拆解/放大展示...',
    body: '{productName} 拆解/放大展示{keyFeatures}，使用引线/序号标注（mock up 风格），浅灰背景；{style}；信息图式商详图，1688 主推卖点页',
  },
  {
    id: 'type-package',
    category: 'PRODUCT_TYPE',
    name: '包装展示',
    preview: '{productName} 完整外包装立体展示...',
    body: '{productName} 完整外包装立体展示，含品牌 LOGO 位、产品标签、防伪贴等元素；{keyFeatures} 在包装上突出；{style}；包装摄影，1688 商详图',
  },
  {
    id: 'type-material',
    category: 'PRODUCT_TYPE',
    name: '材质展示',
    preview: '{productName} 材质/面料特写...',
    body: '{productName} 材质/面料特写，强烈突出纹理（金属拉丝、木纹、织物编织、塑料颗粒等）；近距微距；{keyFeatures} 材质相关卖点；{style}；高细节材质摄影',
  },
];

// 分类显示名
export const CATEGORY_LABELS: Record<string, string> = {
  SCENE: '使用场景',
  PRODUCT_TYPE: '产品图类型',
};
