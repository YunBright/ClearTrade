import { ChangeDetectionStrategy, Component } from '@angular/core';
import { EntityCrudComponent } from '../../shared/entity-crud.component';
import { CUSTOMER_CONFIG } from '../entity-configs';

@Component({
  selector: 'app-customer-list',
  imports: [EntityCrudComponent],
  template: '<app-entity-crud [config]="config" />',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CustomerListComponent {
  protected readonly config = CUSTOMER_CONFIG;
}
