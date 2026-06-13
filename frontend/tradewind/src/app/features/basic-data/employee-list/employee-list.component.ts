import { ChangeDetectionStrategy, Component } from '@angular/core';
import { EntityCrudComponent } from '../../shared/entity-crud.component';
import { EMPLOYEE_CONFIG } from '../entity-configs';

@Component({
  selector: 'app-employee-list',
  imports: [EntityCrudComponent],
  template: '<app-entity-crud [config]="config" />',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class EmployeeListComponent {
  protected readonly config = EMPLOYEE_CONFIG;
}
