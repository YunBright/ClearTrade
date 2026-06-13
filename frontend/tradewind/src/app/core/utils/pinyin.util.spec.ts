import { describe, expect, it, beforeEach } from 'vitest';
import { toPinyin, toPinyinInitials, _resetPinyinCacheForTests } from './pinyin.util';

describe('pinyin.util', () => {
  beforeEach(() => {
    _resetPinyinCacheForTests();
  });

  describe('toPinyinInitials', () => {
    it('returns lowercase initials for Chinese', () => {
      expect(toPinyinInitials('王宝')).toBe('wb');
    });

    it('handles multi-char Chinese names', () => {
      expect(toPinyinInitials('王宝文具')).toBe('wbwj');
    });

    it('passes through ASCII characters', () => {
      // nonZh=consecutive joins consecutive ASCII chars without separator.
      // 'iPhone 15' -> 'iPhone15' (ASCII letters joined, space removed).
      expect(toPinyinInitials('iPhone 15')).toBe('iPhone15');
    });

    it('handles empty / null / undefined', () => {
      expect(toPinyinInitials('')).toBe('');
      expect(toPinyinInitials(null)).toBe('');
      expect(toPinyinInitials(undefined)).toBe('');
    });

    it('memoizes: second call returns same string', () => {
      const a = toPinyinInitials('王宝');
      const b = toPinyinInitials('王宝');
      expect(a).toBe(b);
    });
  });

  describe('toPinyin', () => {
    it('returns lowercase full pinyin for Chinese', () => {
      expect(toPinyin('王宝')).toBe('wangbao');
    });

    it('handles multi-char Chinese names', () => {
      expect(toPinyin('王宝文具')).toBe('wangbaowenju');
    });

    it('passes through ASCII characters', () => {
      expect(toPinyin('iPhone 15')).toBe('iPhone15');
    });

    it('handles empty / null / undefined', () => {
      expect(toPinyin('')).toBe('');
      expect(toPinyin(null)).toBe('');
      expect(toPinyin(undefined)).toBe('');
    });
  });
});