import { pinyin } from 'pinyin-pro';

/**
 * 拼音工具 —— 给中文名字生成拼音首字母和全拼，用于搜索下拉匹配。
 *
 * 设计要点：
 * - 模块级 Map 缓存：同一份字符串在 SPA 会话内只算一次。
 * - 调用方使用 `pinyin` 大库约 30 KB gzip，已在 package.json 加入。
 * - 全部 API 是纯函数，不依赖 Angular DI，方便单元测试和服务端复用。
 */

const initialsCache = new Map<string, string>();
const fullCache = new Map<string, string>();

/**
 * 把任意字符串转换成小写首字母串，用于"首字母搜索"。
 * "王宝" -> "wb"、"王宝文具" -> "wbwj"、"iPhone 15" -> "iPhone 15"
 *
 * - 中文按字取首字母，拼音之间无空格。
 * - 数字、ASCII 字母、标点等非中文字符按原样保留且彼此相连。
 */
export function toPinyinInitials(text: string | null | undefined): string {
  if (!text) return '';
  const hit = initialsCache.get(text);
  if (hit !== undefined) return hit;
  const v = pinyin(text, {
    pattern: 'first',
    toneType: 'none',
    nonZh: 'consecutive',
  }).replace(/\s+/g, '');
  initialsCache.set(text, v);
  return v;
}

/**
 * 把任意字符串转换成小写全拼（无音调、无分隔符），用于"全拼模糊搜索"。
 * "王宝" -> "wangbao"、"王宝文具" -> "wangbaowenju"、"iPhone 15" -> "iPhone 15"
 */
export function toPinyin(text: string | null | undefined): string {
  if (!text) return '';
  const hit = fullCache.get(text);
  if (hit !== undefined) return hit;
  const v = pinyin(text, {
    toneType: 'none',
    nonZh: 'consecutive',
  }).replace(/\s+/g, '');
  fullCache.set(text, v);
  return v;
}

/** 仅供测试使用：清空模块级缓存，验证重新计算行为。 */
export function _resetPinyinCacheForTests(): void {
  initialsCache.clear();
  fullCache.clear();
}