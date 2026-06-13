import { ChangeDetectionStrategy, Component } from '@angular/core';
import { EntityCrudComponent } from '../../shared/entity-crud.component';
import { CATEGORY_CONFIG } from '../entity-configs';

@Component({
  selector: 'app-category-list',
  imports: [EntityCrudComponent],
  template: '<app-entity-crud [config]="config" />',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CategoryListComponent {
  protected readonly config = CATEGORY_CONFIG;
}
