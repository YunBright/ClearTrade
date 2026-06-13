import { ChangeDetectionStrategy, Component } from '@angular/core';
import { EntityCrudComponent } from '../../shared/entity-crud.component';
import { UNIT_CONFIG } from '../entity-configs';

@Component({
  selector: 'app-unit-list',
  imports: [EntityCrudComponent],
  template: '<app-entity-crud [config]="config" />',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class UnitListComponent {
  protected readonly config = UNIT_CONFIG;
}
