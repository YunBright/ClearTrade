// 商品图提示词组织器 —— 类型定义
// 与后端 model.PromptItem / PromptSet 通过 JSON 对齐

export type SceneKey =
  | '居家生活'
  | '日常使用'
  | '餐厅饭店'
  | '卧室宿舍'
  | '户外活动'
  | '办公场景'
  | '送礼场景'
  | '其他';

export type CategoryKey = 'SCENE' | 'PRODUCT_TYPE';

export interface PromptItem {
  id: string; // 客户端 uuid（crypto.randomUUID()）
  index: number; // 1-based 序号
  title: string; // 图 N
  scene: SceneKey | string; // select value
  productName: string;
  keyFeatures: string;
  style: string;
  finalPrompt: string; // 自动生成 / 模板覆盖 / 用户手改
}

export interface PromptTemplate {
  id: string; // 'scene-home' / 'type-white-bg' / ...
  category: CategoryKey; // 'SCENE' | 'PRODUCT_TYPE'
  name: string; // '居家生活'
  preview: string; // body 头 40 字（占位符原样）
  body: string; // 含 {productName} {keyFeatures} {style} 占位符
}

export interface PromptSetDto {
  id: number;
  name: string;
  items: PromptItem[];
  enabled: boolean;
  created_at: string;
  updated_at: string;
}

// 场景 → 自然语言描述（用于自动生成的「场景」段）
export const SCENE_HINTS: Record<string, string> = {
  '居家生活': '温馨现代客厅一角，浅木色茶几，暖色自然光，绿植点缀',
  '日常使用': '真实日常使用场景，主体自然放置在桌面上，背景虚化但有生活感',
  '餐厅饭店': '精致餐厅桌面，瓷盘/银餐具/玻璃杯搭配，餐厅暖黄灯光氛围',
  '卧室宿舍': '卧室或大学宿舍一角，床品/书本做背景，暖色台灯',
  '户外活动': '户外自然场景（露营草地/城市街角/阳光下台阶），自然日光',
  '办公场景': '现代办公桌一角，简洁专业，柔光台灯',
  '送礼场景': '精致礼盒/丝带/贺卡氛围，柔光',
  '其他': '中性简洁背景，主体居中',
};

// 场景 → 自动生成时额外补一句的「该场景适配」标签（显示在 slot 卡片上）
export const SCENE_TAGS: Record<string, string> = {
  '居家生活': '客厅',
  '日常使用': '日常',
  '餐厅饭店': '餐饮',
  '卧室宿舍': '卧室',
  '户外活动': '户外',
  '办公场景': '办公',
  '送礼场景': '礼品',
  '其他': '通用',
};
