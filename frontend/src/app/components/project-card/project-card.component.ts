import { Component, inject, input, OnDestroy, OnInit, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MatCardModule } from '@angular/material/card';
import { MatListModule } from '@angular/material/list';
import { MatIconModule } from '@angular/material/icon';
import { MatButtonModule } from '@angular/material/button';
import { MatChipsModule } from '@angular/material/chips';
import { MatDividerModule } from '@angular/material/divider';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { Project } from '../../models/project.model';
import { ProjectService, ServiceStatus } from '../../services/project.service';

@Component({
  selector: 'app-project-card',
  standalone: true,
  imports: [
    CommonModule,
    MatCardModule,
    MatListModule,
    MatIconModule,
    MatButtonModule,
    MatChipsModule,
    MatDividerModule,
    MatProgressSpinnerModule,
  ],
  templateUrl: './project-card.component.html',
  styleUrl: './project-card.component.scss',
})
export class ProjectCardComponent implements OnInit, OnDestroy {
  project = input.required<Project>();

  private projectService = inject(ProjectService);
  private pollInterval: ReturnType<typeof setInterval> | null = null;

  statuses = signal<Record<string, ServiceStatus>>({});
  loading = signal<Record<string, boolean>>({});

  ngOnInit() {
    this.pollStatuses();
    this.pollInterval = setInterval(() => this.pollStatuses(), 3000);
  }

  ngOnDestroy() {
    if (this.pollInterval) clearInterval(this.pollInterval);
  }

  private pollStatuses() {
    for (const service of this.project().services) {
      this.projectService
        .getServiceStatus(this.project().name, service.name)
        .subscribe({ next: (res) => this.setStatus(service.name, res.status) });
    }
  }

  private setStatus(serviceName: string, status: ServiceStatus) {
    this.statuses.update((s) => ({ ...s, [serviceName]: status }));
  }

  private setLoading(serviceName: string, value: boolean) {
    this.loading.update((l) => ({ ...l, [serviceName]: value }));
  }

  getStatus(serviceName: string): ServiceStatus {
    return this.statuses()[serviceName] ?? 'stopped';
  }

  isLoading(serviceName: string): boolean {
    return this.loading()[serviceName] ?? false;
  }

  start(serviceName: string) {
    this.setLoading(serviceName, true);
    this.projectService.startService(this.project().name, serviceName).subscribe({
      next: () => {
        this.setStatus(serviceName, 'running');
        this.setLoading(serviceName, false);
      },
      error: () => this.setLoading(serviceName, false),
    });
  }

  stop(serviceName: string) {
    this.setLoading(serviceName, true);
    this.projectService.stopService(this.project().name, serviceName).subscribe({
      next: () => {
        this.setStatus(serviceName, 'stopped');
        this.setLoading(serviceName, false);
      },
      error: () => this.setLoading(serviceName, false),
    });
  }
}
