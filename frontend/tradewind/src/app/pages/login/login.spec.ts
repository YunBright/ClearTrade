import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { describe, it, expect, beforeEach } from 'vitest';

import { Login } from './login';

describe('Login', () => {
  let component: Login;
  let fixture: ComponentFixture<Login>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [Login],
      providers: [provideRouter([])],
    }).compileComponents();

    fixture = TestBed.createComponent(Login);
    component = fixture.componentInstance;
    await fixture.whenStable();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('should mark the form invalid when empty', () => {
    expect((component as unknown as { form: { invalid: boolean } }).form.invalid).toBe(true);
  });

  it('should accept valid credentials', () => {
    const form = (component as unknown as {
      form: { setValue: (v: unknown) => void; valid: boolean };
    }).form;
    form.setValue({
      username: 'admin',
      password: 'admin123',
      remember: true,
    });
    expect(form.valid).toBe(true);
  });
});
